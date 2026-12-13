package game

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/Eren-Seyfi/kule-savunma/internal/assets"
	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
	"github.com/Eren-Seyfi/kule-savunma/internal/sound"
)

// Kahraman: her oyunda bir tane, bedava gelir. Askerler gibi yolda
// durup kılıçla dövüşür (Unit'in dövüş kodunu kullanır), ama:
//
//   - Oyuncu onu seçip yolda istediği yere yürütür.
//   - Verdiği hasar kadar deneyim kazanır, oyun içinde heroMaxLevel'e
//     kadar seviye atlar; her seviye canını ve hasarını artırır.
//   - Bosslara da saldırır (onları durduramaz).
//   - Ölünce heroRespawn sonra son gönderildiği yerde dirilir.
//   - Kılıç Fırtınası [E]: çevresindeki herkesi (uçanlar ve bosslar
//     dahil) vurur, yer düşmanlarını kısa süre dondurur.

const (
	heroMaxLevel = 5
	heroRespawn  = 15 * TPS
	heroScale    = 1.3
	heroPickR    = 0.45 * TileSize // tıklamanın kahramanı seçtiği yarıçap
	heroStartAt  = 0.6             // oyun başında ana yolun bu oranındaki noktada durur

	heroAbilityCooldown = 25 * TPS
	heroAbilityRadius   = 1.6 * TileSize
	heroAbilityFreeze   = TPS * 3 / 2
)

// heroLevel, kahramanın bir seviyedeki değerleri. XP, o seviyeye
// çıkmak için gereken toplam deneyim (verilen toplam hasar).
type heroLevel struct {
	XP      float64
	HP      float64
	Damage  float64 // kılıç darbesi
	Ability float64 // Kılıç Fırtınası hasarı
}

var heroLevels = [heroMaxLevel]heroLevel{
	{XP: 0, HP: 360, Damage: 28, Ability: 80},
	{XP: 250, HP: 480, Damage: 38, Ability: 120},
	{XP: 700, HP: 600, Damage: 48, Ability: 160},
	{XP: 1500, HP: 720, Damage: 58, Ability: 200},
	{XP: 3000, HP: 840, Damage: 68, Ability: 240},
}

// colHero, kahramanın boyası, seçim halkası ve yazıları.
var colHero = color.RGBA{255, 200, 80, 255}

// Hero, oyuncunun kahramanı. Dövüşen gövdesi bir Unit'tir: düşmanın
// blocker'ı olabilsin ve askerlerin hedef/dövüş kodu aynen işlesin.
type Hero struct {
	Unit
	Level   int // 0 = 1. seviye
	ability int // Kılıç Fırtınası'nın kalan bekleme süresi (tick)
}

// newHero, kahramanı at noktasında 1. seviyede yaratır.
func newHero(at geom.Vec) *Hero {
	h := &Hero{}
	h.Unit = Unit{
		Pos: at, rally: at, squad: 1, look: 2,
		AttackAge: unitAttackTicks, fightsBosses: true,
	}
	h.applyLevel()
	h.HP = h.MaxHP
	return h
}

// stats, kahramanın şimdiki seviyesinin değerleri.
func (h *Hero) stats() heroLevel { return heroLevels[h.Level] }

// applyLevel, seviyenin canını ve hasarını kahramana yazar. Can, azami
// can arttığı kadar artar: seviye atlamak yaralı kahramanı da güçlendirir.
func (h *Hero) applyLevel() {
	s := h.stats()
	if !h.Dead() {
		h.HP += s.HP - h.MaxHP
	}
	h.MaxHP, h.damage = s.HP, s.Damage
}

// XPProgress, sıradaki seviyeye ilerleme (0..1); son seviyede 1.
func (h *Hero) XPProgress() float64 {
	if h.Level >= heroMaxLevel-1 {
		return 1
	}
	from, to := heroLevels[h.Level].XP, heroLevels[h.Level+1].XP
	return min(1, (h.dealt-from)/(to-from))
}

// levelUp, deneyim yettiyse seviye atlatır; atladıysa true.
func (h *Hero) levelUp() bool {
	up := false
	for h.Level < heroMaxLevel-1 && h.dealt >= heroLevels[h.Level+1].XP {
		h.Level++
		up = true
	}
	if up {
		h.applyLevel()
	}
	return up
}

// RespawnIn, ölü kahramanın dirilmesine kalan tick (yaşıyorsa 0).
func (h *Hero) RespawnIn() int {
	if !h.Dead() {
		return 0
	}
	return max(0, heroRespawn-h.deadTicks)
}

// AbilityReady, Kılıç Fırtınası kullanılabilir mi?
func (h *Hero) AbilityReady() bool { return !h.Dead() && h.ability == 0 }

// Update, kahramanı bir tick ilerletir.
func (h *Hero) Update(enemies []*Enemy) []*Effect {
	h.Age++
	if h.AttackAge < unitAttackTicks {
		h.AttackAge++
	}
	if h.ability > 0 {
		h.ability--
	}
	if h.Dead() {
		h.deadTicks++
		if h.deadTicks < heroRespawn {
			return nil
		}
		h.HP, h.Pos, h.deadTicks = h.MaxHP, h.rally, 0
		return []*Effect{{Style: effectSprite, Sprite: fxRespawn, Pos: h.Pos}}
	}
	fx := h.act(enemies, h.rally)
	if h.levelUp() {
		fx = append(fx, &Effect{Style: effectSprite, Sprite: fxLevelUp, Pos: h.Pos.Add(geom.Vec{Y: 20})})
	}
	return fx
}

// moveTo, kahramanı at noktasına gönderir: dövüştüğünü bırakıp yürür.
func (h *Hero) moveTo(at geom.Vec) {
	h.release()
	h.rally = at
}

// stormTargets, Kılıç Fırtınası'nın vuracağı düşmanlar.
func (h *Hero) stormTargets(enemies []*Enemy) []*Enemy {
	var hit []*Enemy
	for _, e := range enemies {
		if e.Active() && !e.Phased() && e.Pos.Dist(h.Pos) <= heroAbilityRadius {
			hit = append(hit, e)
		}
	}
	return hit
}

// storm, Kılıç Fırtınası: çevredeki herkese hasar, yer düşmanlarına
// donma. Verilen hasar deneyime sayılır.
func (h *Hero) storm(enemies []*Enemy) []*Effect {
	dmg := h.stats().Ability
	for _, e := range h.stormTargets(enemies) {
		hp := e.HP
		e.Hit(dmg)
		h.dealt += hp - max(e.HP, 0)
		if !e.Flying() && !e.Kind.Spec().Boss {
			e.Freeze(heroAbilityFreeze)
		}
	}
	h.ability = heroAbilityCooldown
	h.AttackAge = 0
	return []*Effect{{Style: effectBlast, Pos: h.Pos, Radius: heroAbilityRadius, Tint: color.NRGBA{255, 210, 90, 255}, Life: blastTicks}}
}

// --- Game tarafı ----------------------------------------------------------

// heroStart, oyun başında kahramanın durduğu yer: ana yolun heroStartAt
// oranındaki nokta (girişe de çıkışa da yakın değil).
func heroStart(l *Level) geom.Vec {
	r := l.Routes[0]
	left := r.Length * heroStartAt
	wps := r.Waypoints
	for i := 1; i < len(wps); i++ {
		seg := wps[i].Dist(wps[i-1])
		if left <= seg {
			return wps[i-1].Add(wps[i].Sub(wps[i-1]).Normalize().Scale(left)).Add(geom.Vec{Y: unitIdleOffsetY})
		}
		left -= seg
	}
	return wps[len(wps)-1]
}

// updateHero, kahramanı bir tick ilerletir.
func (g *Game) updateHero() {
	if g.hero == nil {
		return
	}
	g.effects = append(g.effects, g.hero.Update(g.enemies)...)
}

// heroAt, (x, y) noktası yaşayan kahramanın üstünde mi?
func (g *Game) heroAt(x, y int) bool {
	h := g.hero
	if h == nil || h.Dead() {
		return false
	}
	body := h.Pos.Add(geom.Vec{Y: -12}) // tıklama gövdenin ortasına göre
	return body.Dist(geom.Vec{X: float64(x), Y: float64(y)}) <= heroPickR
}

// selectHero, kahramanı seçer (H ya da kahramana tıklama). İkinci basış
// seçimi kaldırır.
func (g *Game) selectHero() {
	if g.heroSelected {
		g.heroSelected = false
		return
	}
	g.cancelAim()
	g.heroSelected = true
	g.selected, g.menuOpen, g.itemShopOpen = nil, false, false
}

// heroCanGo, kahraman (x, y)'ye gönderilebilir mi (yakında yol var mı)?
// Yoksa tıklama haritaya gider: başka bir kuleyi seçer ya da kurma
// menüsünü açar.
func (g *Game) heroCanGo(x, y int) bool {
	_, ok := g.deployPoint(geom.Vec{X: float64(x), Y: float64(y)})
	return ok
}

// orderHero, seçili kahramanı pos'a en yakın yol karosuna gönderir.
// Yol uzaksa kahraman seçili kalır, oyuncu başka yere tıklayabilir.
func (g *Game) orderHero(pos geom.Vec) {
	at, ok := g.deployPoint(pos)
	if !ok {
		g.showMessage(T("Kahraman sadece yola gidebilir"))
		return
	}
	g.hero.moveTo(at)
	g.effects = append(g.effects, &Effect{Style: effectSprite, Sprite: fxSparkle, Pos: at})
}

// useHeroAbility, Kılıç Fırtınası'nı kullanır.
func (g *Game) useHeroAbility() {
	h := g.hero
	if h == nil || !h.AbilityReady() {
		return
	}
	g.effects = append(g.effects, h.storm(g.enemies)...)
	g.play(sound.Explosion)
	g.shake(0.3)
}

// heroButtonRect, alt paneldeki kahraman düğmesi: takviyenin sağında.
func heroButtonRect() image.Rectangle {
	r := reinforceButtonRect()
	return image.Rect(r.Max.X+8, r.Min.Y, col2X-panelPad, r.Max.Y)
}

func (g *Game) heroButton() button {
	label := T("Kahraman [H]")
	if n := g.hero.RespawnIn(); n > 0 {
		label = fmt.Sprintf(T("Ölü %d sn"), (n+TPS-1)/TPS)
	}
	return button{
		rect: heroButtonRect(), label: label, keys: []ebiten.Key{ebiten.KeyH},
		enabled: true, active: g.heroSelected, action: g.selectHero,
	}
}

// heroAbilityButton, kahraman seçiliyken 3. sütunun altındaki yetenek düğmesi.
func (g *Game) heroAbilityButton() button {
	r, _, _ := selectedTowerRects()
	b := button{
		rect: r, label: T("Yetenek [E]"), sub: T("Kılıç Fırtınası"),
		keys: []ebiten.Key{ebiten.KeyE}, enabled: g.hero.AbilityReady(), action: g.useHeroAbility,
	}
	switch {
	case g.hero.Dead():
		b.sub = T("kahraman ölü")
	case g.hero.ability > 0:
		b.sub = fmt.Sprintf(T("%d sn"), (g.hero.ability+TPS-1)/TPS)
	}
	return b
}

// drawHero, kahramanı askerlerin çizimiyle, altın renkte ve büyük çizer;
// seçiliyse ayağının altında bir halka ve gideceği yer görünür.
func (g *Game) drawHero(screen *ebiten.Image) {
	h := g.hero
	if h == nil || (h.Dead() && h.deadTicks > corpseTicks) {
		return
	}
	if g.heroSelected && !h.Dead() {
		x, y := float32(h.Pos.X), float32(h.Pos.Y+14)
		vector.StrokeCircle(screen, x, y, 16, 2, colHero, true)
	}
	sheet := g.art.Knight
	var row, col int
	switch {
	case h.Dead():
		row = assets.UnitDeath
		n := sheet.Frames(row)
		col = min(h.deadTicks*n/unitDeathTicks, n-1)
	case h.AttackAge < unitAttackTicks:
		row = assets.UnitAttack
		col = h.AttackAge * sheet.Frames(row) / unitAttackTicks
	case h.Moving:
		row = assets.UnitWalk
		col = (h.Age / animFrameTicks) % sheet.Frames(row)
	default:
		row = assets.UnitIdle
		col = (h.Age / animFrameTicks) % sheet.Frames(row)
	}
	var cs ebiten.ColorScale
	cs.Scale(1.35, 1.1, 0.55, 1) // altın zırh
	drawSpriteCS(screen, sheet.Frame(row, col), h.Pos, 0, heroScale, h.FaceLeft, cs)
	if h.Dead() {
		return
	}
	// Can çubuğu her zaman görünür; altında deneyim çubuğu.
	const w, bh = 30, 3
	x, y := float32(h.Pos.X)-w/2, float32(h.Pos.Y)-34
	vector.FillRect(screen, x-1, y-1, w+2, 2*bh+3, colHPBorder, false)
	vector.FillRect(screen, x, y, w, bh, colHPBack, false)
	vector.FillRect(screen, x, y, w*float32(h.HP/h.MaxHP), bh, colUnitHP, false)
	vector.FillRect(screen, x, y+bh+1, w*float32(h.XPProgress()), bh, colHero, false)
}

// drawHeroOrder, kahraman seçiliyken gideceği yeri ve imlecin altındaki
// hedefi gösterir: yol yakınsa yeşil, değilse kırmızı halka.
func (g *Game) drawHeroOrder(screen *ebiten.Image) {
	h := g.hero
	if !g.heroSelected || h == nil {
		return
	}
	vector.StrokeCircle(screen, float32(h.rally.X), float32(h.rally.Y+14), float32(unitEngageRange), 1.5,
		color.NRGBA{255, 200, 80, 120}, true)
	if g.mouseY >= hudTop || g.heroAt(g.mouseX, g.mouseY) {
		return
	}
	at, ok := g.deployPoint(geom.Vec{X: float64(g.mouseX), Y: float64(g.mouseY)})
	clr := colReinforce
	if !ok {
		at, clr = geom.Vec{X: float64(g.mouseX), Y: float64(g.mouseY)}, colNoDeploy
	}
	vector.StrokeCircle(screen, float32(at.X), float32(at.Y+14), 14, 2, clr, true)
}

// heroInfoLines, kahraman seçiliyken 3. sütunun yazıları.
func (g *Game) heroInfoLines() (head, stats string) {
	h := g.hero
	head = fmt.Sprintf(T("Kahraman  Seviye %d"), h.Level+1)
	switch {
	case h.Dead():
		stats = fmt.Sprintf(T("%d sn sonra dirilir"), (h.RespawnIn()+TPS-1)/TPS)
	case h.Level >= heroMaxLevel-1:
		stats = fmt.Sprintf(T("Can %.0f/%.0f  Hasar %.0f"), h.HP, h.MaxHP, h.damage)
	default:
		stats = fmt.Sprintf(T("Can %.0f/%.0f  Hasar %.0f  %%%.0f"), h.HP, h.MaxHP, h.damage, h.XPProgress()*100)
	}
	return head, stats
}
