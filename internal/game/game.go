// Package game, kule savunma oyununun durumunu ve ebiten.Game
// arayüzünü (Update / Draw / Layout) içerir.
package game

import (
	"fmt"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/Eren-Seyfi/kule-savunma/internal/assets"
	"github.com/Eren-Seyfi/kule-savunma/internal/save"
)

// Screen, oyunun hangi ekranda olduğu. Sadece screenPlaying'de zaman akar.
type Screen int

const (
	screenMenu Screen = iota
	screenHelp
	screenMapSelect
	screenPlaying
	screenPaused
	screenGameOver
	screenVictory
)

// Game, oyunun tüm durumu. ebiten.Game arayüzünü uygular.
type Game struct {
	screen Screen
	quit   bool // true olunca Update ebiten.Termination döner

	mapIndex int // maps içinde oynanan harita

	// Kalıcı ilerleme. saveProgress nil ise (testler) diske yazılmaz.
	progress     save.Progress
	saveProgress func(save.Progress) error

	level       *Level
	towers      []*Tower
	occupied    [GridW][GridH]bool // kule olan kareler (O(1) kontrol)
	enemies     []*Enemy
	projectiles []*Projectile
	effects     []*Effect
	corpses     []*Corpse

	money int
	lives int
	wave  int

	waveActive bool
	waveSpec   WaveSpec
	waveTicks  int // dalga başladığından beri geçen tick
	toSpawn    int // bu dalgada çıkacak kalan düşman sayısı
	spawnTimer int

	// Oyuncunun o anki niyeti: ya kurma modundadır (building) ya da
	// bir kule seçmiştir (selected). İkisi aynı anda olmaz.
	building  bool
	buildKind TowerKind
	selected  *Tower

	mouseX, mouseY   int
	hoverTX, hoverTY int
	message          string
	messageTimer     int

	art         *assets.Art     // nil olabilir (testler); o zaman Draw bir şey çizmez
	mapImage    *ebiten.Image   // statik harita; bir kez çizilip önbelleğe alınır
	shadowImage *ebiten.Image   // uçanların gölgesi (bir kez oluşturulur)
	previews    []*ebiten.Image // harita seçim ekranındaki küçük haritalar
}

var _ ebiten.Game = (*Game)(nil) // derleme zamanı arayüz kontrolü

// New, ana menüde bekleyen yeni bir oyun oluşturur. art, çizim için
// gereken görsellerdir; sadece mantığı test eden kod nil verebilir.
func New(art *assets.Art) *Game {
	g := &Game{art: art, progress: save.New()}
	g.loadMap(0)
	g.screen = screenMenu
	return g
}

// loadMap, i. haritada sıfırdan bir oyun kurar. Oturum boyunca geçerli
// olanlar (görseller, kazanılan haritalar) korunur; harita resmi sadece
// harita değiştiyse yeniden çizilir.
func (g *Game) loadMap(i int) {
	def := maps[i]
	fresh := Game{
		screen:       screenPlaying,
		art:          g.art,
		progress:     g.progress,
		saveProgress: g.saveProgress,
		shadowImage:  g.shadowImage,
		previews:     g.previews,
		mapIndex:     i,
		level:        def.Level(),
		money:        def.StartMoney,
		lives:        startLives,
	}
	if i == g.mapIndex {
		fresh.mapImage = g.mapImage
	}
	*g = fresh
}

// UseProgress, diskten okunmuş ilerlemeyi yükler. persist, yeni bir
// zafer olunca ilerlemeyi kaydetmek için çağrılır.
func (g *Game) UseProgress(p save.Progress, persist func(save.Progress) error) {
	g.progress, g.saveProgress = p, persist
}

// cleared, i. harita en az bir kez kazanıldı mı?
func (g *Game) cleared(i int) bool { return g.progress.Cleared(maps[i].ID) }

// unlocked, i. harita oynanabilir mi? İlk harita hep açık; diğerleri
// bir öncekini kazanınca açılır.
func (g *Game) unlocked(i int) bool { return i == 0 || g.cleared(i-1) }

// restart, aynı haritayı baştan başlatır.
func (g *Game) restart() { g.loadMap(g.mapIndex) }

// mapDef, oynanan haritanın tanımı.
func (g *Game) mapDef() MapDef { return maps[g.mapIndex] }

// hasNextMap, kazanılan haritadan sonra oynanacak bir harita var mı?
func (g *Game) hasNextMap() bool { return g.mapIndex+1 < len(maps) }

// Update, girdiyi işler ve oyun sürüyorsa dünyayı bir tick ilerletir.
func (g *Game) Update() error {
	g.readInput()
	if g.quit {
		return ebiten.Termination
	}
	if g.screen == screenPlaying {
		g.step()
	}
	return nil
}

// step, oyun dünyasını bir tick ilerletir.
func (g *Game) step() {
	g.updateWave()

	for _, e := range g.enemies {
		e.Update(g.level)
	}
	for _, e := range g.enemies {
		if e.HealPulse(g.enemies) {
			g.effects = append(g.effects, &Effect{Style: effectHeal, Pos: e.Pos, Radius: healRadius, Life: healFxTicks})
		}
	}
	for _, t := range g.towers {
		p, fx := t.Update(g.enemies)
		if p != nil {
			g.projectiles = append(g.projectiles, p)
		}
		g.effects = append(g.effects, fx...)
	}
	for _, p := range g.projectiles {
		if fx := p.Update(g.enemies); fx != nil {
			g.effects = append(g.effects, fx)
		}
	}
	for _, fx := range g.effects {
		fx.Update()
	}
	for _, c := range g.corpses {
		c.Update()
	}

	g.removeFinished()

	if g.messageTimer > 0 {
		g.messageTimer--
	}
	if g.lives <= 0 {
		g.lives = 0
		g.screen = screenGameOver
		g.building, g.selected = false, nil
	}
}

// Layout, iç çözünürlüğü sabit tutar; ebiten pencereye ölçekler.
func (g *Game) Layout(_, _ int) (int, int) {
	return ScreenWidth, ScreenHeight
}

// --- Oyuncu eylemleri -------------------------------------------------
// Girdi (input.go) ve düğmeler (ui.go) sadece bu fonksiyonları çağırır;
// testler de aynılarını çağırarak oyunu fare/klavye olmadan sınar.

// toggleBuild, kule türü için kurma moduna girer; aynı türdeysen çıkar.
func (g *Game) toggleBuild(kind TowerKind) {
	if g.building && g.buildKind == kind {
		g.building = false
		return
	}
	g.building, g.buildKind, g.selected = true, kind, nil
}

// clickTile, haritada sol tık: kurma modunda kurar, değilse kule seçer.
func (g *Game) clickTile(tx, ty int) {
	if g.building {
		g.tryBuild(tx, ty)
		return
	}
	g.selected = g.towerAt(tx, ty)
}

// cancel, sağ tık / Esc: önce kurma modunu, sonra seçimi kapatır.
// Kapatacak bir şey yoksa false döner (Esc o zaman menüyü açar).
func (g *Game) cancel() bool {
	switch {
	case g.building:
		g.building = false
	case g.selected != nil:
		g.selected = nil
	default:
		return false
	}
	return true
}

func (g *Game) canBuild(tx, ty int) bool {
	return inBounds(tx, ty) && !g.level.IsPath(tx, ty) &&
		!g.level.IsBlocked(tx, ty) && !g.occupied[tx][ty]
}

func (g *Game) tryBuild(tx, ty int) {
	if !g.canBuild(tx, ty) {
		return
	}
	cost := g.buildKind.BuildCost()
	if g.money < cost {
		g.showMessage("Yetersiz altın!")
		return
	}
	g.money -= cost
	t := NewTower(g.buildKind, tx, ty)
	t.StartConstruction()
	g.towers = append(g.towers, t)
	g.occupied[tx][ty] = true
}

func (g *Game) towerAt(tx, ty int) *Tower {
	for _, t := range g.towers {
		if t.TX == tx && t.TY == ty {
			return t
		}
	}
	return nil
}

// upgradeSelected, seçili kuleyi parası yetiyorsa bir seviye yükseltir.
func (g *Game) upgradeSelected() {
	t := g.selected
	if t == nil || !t.CanUpgrade() {
		return
	}
	if g.money < t.UpgradeCost() {
		g.showMessage("Yetersiz altın!")
		return
	}
	g.money -= t.UpgradeCost()
	t.Upgrade()
}

// sellSelected, seçili kuleyi kaldırır ve bedelinin bir kısmını geri verir.
func (g *Game) sellSelected() {
	t := g.selected
	if t == nil {
		return
	}
	g.money += t.SellValue()
	g.effects = append(g.effects, &Effect{Style: effectCollapse, Pos: t.Pos, Kind: t.Kind, Level: t.Level, Life: collapseTicks})
	g.occupied[t.TX][t.TY] = false
	g.towers = slices.DeleteFunc(g.towers, func(o *Tower) bool { return o == t })
	g.selected = nil
}

func (g *Game) startWave() {
	if g.waveActive || g.screen != screenPlaying || g.wave >= g.mapDef().Waves {
		return
	}
	g.wave++
	g.waveSpec = g.waveFor(g.wave)
	g.toSpawn = g.waveSpec.Count
	g.spawnTimer = 0
	g.waveTicks = 0
	g.waveActive = true
	msg := fmt.Sprintf("Dalga %d: %d × %s", g.wave, g.waveSpec.Count, g.waveSpec.Kind.Spec().Name)
	if g.waveSpec.Kind.Spec().Flying {
		msg += " (uçan!)"
	}
	g.showMessage(msg)
}

// --- Dünya -------------------------------------------------------------

func (g *Game) updateWave() {
	if !g.waveActive {
		return
	}
	g.waveTicks++
	if g.toSpawn > 0 {
		g.spawnTimer--
		if g.spawnTimer <= 0 {
			g.enemies = append(g.enemies, NewEnemy(g.level, g.waveSpec))
			g.toSpawn--
			g.spawnTimer = spawnInterval
		}
		return
	}
	if len(g.enemies) == 0 {
		g.waveActive = false
		g.money += g.waveSpec.ClearBonus
		g.showMessage(fmt.Sprintf("Dalga bitti! +%d altın", g.waveSpec.ClearBonus))
		if g.wave >= g.mapDef().Waves {
			g.win()
		}
	}
}

// win, haritayı kazandırır: ilerlemeyi işler, gerekirse diske yazar ve
// zafer ekranını açar.
func (g *Game) win() {
	g.screen = screenVictory
	g.building, g.selected = false, nil

	firstWin := !g.cleared(g.mapIndex)
	if g.progress.Record(g.mapDef().ID, g.lives) && g.saveProgress != nil {
		if err := g.saveProgress(g.progress); err != nil {
			g.showMessage("İlerleme kaydedilemedi!")
			return
		}
	}
	if firstWin && g.hasNextMap() {
		g.showMessage("Yeni harita açıldı: " + maps[g.mapIndex+1].Name)
	}
}

// waveFor, bu haritada n. dalganın değerleri: ortak zorluk eğrisi
// (waveSpec) haritanın can çarpanıyla ölçeklenir.
func (g *Game) waveFor(n int) WaveSpec {
	w := waveSpec(n)
	w.EnemyHP *= g.mapDef().HPScale
	return w
}

// removeFinished, ölen/kaçan düşmanların sonucunu uygular ve işi
// biten nesneleri listelerden çıkarır.
func (g *Game) removeFinished() {
	var spawned []*Enemy
	for _, e := range g.enemies {
		switch {
		case e.Dead:
			g.money += e.Reward
			g.corpses = append(g.corpses, newCorpse(e))
			spawned = append(spawned, e.Split()...)
		case e.Escaped:
			g.lives -= e.Kind.LivesCost()
		}
	}
	// slices.DeleteFunc yerinde siler ve kalan kuyruğu sıfırlar,
	// böylece silinen işaretçiler çöp toplayıcıya bırakılır.
	g.enemies = slices.DeleteFunc(g.enemies, func(e *Enemy) bool { return !e.Active() })
	g.enemies = append(g.enemies, spawned...) // parçalar silmeden sonra eklenir
	g.projectiles = slices.DeleteFunc(g.projectiles, func(p *Projectile) bool { return p.Done })
	g.effects = slices.DeleteFunc(g.effects, (*Effect).Done)
	g.corpses = slices.DeleteFunc(g.corpses, (*Corpse).Done)
}

// enemiesLeft, bu dalgada henüz ölmemiş/kaçmamış düşman sayısı
// (çıkmayı bekleyenler dahil).
func (g *Game) enemiesLeft() int { return len(g.enemies) + g.toSpawn }

func (g *Game) showMessage(s string) {
	g.message = s
	g.messageTimer = messageDuration
}
