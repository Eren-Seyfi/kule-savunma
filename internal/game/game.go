// Package game, kule savunma oyununun durumunu ve ebiten.Game
// arayüzünü (Update / Draw / Layout) içerir.
package game

import (
	"fmt"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/Eren-Seyfi/kule-savunma/internal/assets"
)

// Game, oyunun tüm durumu. ebiten.Game arayüzünü uygular.
type Game struct {
	level       *Level
	towers      []*Tower
	occupied    [GridW][GridH]bool // kule olan kareler (O(1) kontrol)
	enemies     []*Enemy
	projectiles []*Projectile
	effects     []*Effect
	corpses     []*Corpse

	money    int
	lives    int
	wave     int
	selected TowerKind

	waveActive bool
	waveSpec   WaveSpec
	toSpawn    int // bu dalgada çıkacak kalan düşman sayısı
	spawnTimer int
	gameOver   bool

	hoverTX, hoverTY int
	message          string
	messageTimer     int

	art         *assets.Art   // nil olabilir (testler); o zaman Draw çağrılmamalı
	mapImage    *ebiten.Image // statik harita; bir kez çizilip önbelleğe alınır
	uiLayer     *ebiten.Image // yazılar yarı çözünürlükte buraya çizilip 2x büyütülür
	shadowImage *ebiten.Image // uçanların gölgesi (bir kez oluşturulur)
}

var _ ebiten.Game = (*Game)(nil) // derleme zamanı arayüz kontrolü

// New, başlangıç durumunda yeni bir oyun oluşturur. art, çizim için
// gereken görsellerdir; sadece mantığı test eden kod nil verebilir.
func New(art *assets.Art) *Game {
	return &Game{
		art:      art,
		level:    NewLevel(defaultPath),
		money:    startMoney,
		lives:    startLives,
		selected: TowerArrow,
	}
}

// reset, oyunu baştan başlatır ama yüklenmiş/önbelleğe alınmış görselleri korur.
func (g *Game) reset() {
	fresh := New(g.art)
	fresh.mapImage, fresh.uiLayer, fresh.shadowImage = g.mapImage, g.uiLayer, g.shadowImage
	*g = *fresh
}

// Update, oyun durumunu bir tick ilerletir.
func (g *Game) Update() error {
	g.readInput()

	if g.gameOver {
		return nil
	}

	g.updateWave()

	for _, e := range g.enemies {
		e.Update(g.level)
	}
	for _, t := range g.towers {
		if p := t.Update(g.enemies); p != nil {
			g.projectiles = append(g.projectiles, p)
		}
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
		g.gameOver = true
	}
	return nil
}

// Layout, iç çözünürlüğü sabit tutar; ebiten pencereye ölçekler.
func (g *Game) Layout(_, _ int) (int, int) {
	return ScreenWidth, ScreenHeight
}

func (g *Game) canBuild(tx, ty int) bool {
	return inBounds(tx, ty) && !g.level.IsPath(tx, ty) && !g.occupied[tx][ty]
}

func (g *Game) tryBuild(tx, ty int) {
	if !g.canBuild(tx, ty) {
		return
	}
	spec := g.selected.Spec()
	if g.money < spec.Cost {
		g.showMessage("Yetersiz altin!")
		return
	}
	g.money -= spec.Cost
	g.towers = append(g.towers, NewTower(g.selected, tx, ty))
	g.occupied[tx][ty] = true
}

func (g *Game) startWave() {
	if g.waveActive {
		return
	}
	g.wave++
	g.waveSpec = waveSpec(g.wave)
	g.toSpawn = g.waveSpec.Count
	g.spawnTimer = 0
	g.waveActive = true
	msg := fmt.Sprintf("Dalga %d: %s", g.wave, g.waveSpec.Kind.Spec().Name)
	if g.waveSpec.Kind.Spec().Flying {
		msg += " (UCAN - toplar vuramaz!)"
	}
	g.showMessage(msg)
}

func (g *Game) updateWave() {
	if !g.waveActive {
		return
	}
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
		g.showMessage(fmt.Sprintf("Dalga bitti! +%d altin", g.waveSpec.ClearBonus))
	}
}

// removeFinished, ölen/kaçan düşmanların sonucunu uygular ve işi
// biten nesneleri listelerden çıkarır.
func (g *Game) removeFinished() {
	for _, e := range g.enemies {
		switch {
		case e.Dead:
			g.money += e.Reward
			g.corpses = append(g.corpses, newCorpse(e))
		case e.Escaped:
			g.lives--
		}
	}
	// slices.DeleteFunc yerinde siler ve kalan kuyruğu sıfırlar,
	// böylece silinen işaretçiler çöp toplayıcıya bırakılır.
	g.enemies = slices.DeleteFunc(g.enemies, func(e *Enemy) bool { return !e.Active() })
	g.projectiles = slices.DeleteFunc(g.projectiles, func(p *Projectile) bool { return p.Done })
	g.effects = slices.DeleteFunc(g.effects, (*Effect).Done)
	g.corpses = slices.DeleteFunc(g.corpses, (*Corpse).Done)
}

func (g *Game) showMessage(s string) {
	g.message = s
	g.messageTimer = messageDuration
}
