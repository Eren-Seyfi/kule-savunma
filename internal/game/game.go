// Package game, kule savunma oyununun durumunu ve ebiten.Game
// arayüzünü (Update / Draw / Layout) içerir.
package game

import (
	"fmt"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
)

// Game, oyunun tüm durumu. ebiten.Game arayüzünü uygular.
type Game struct {
	level       *Level
	towers      []*Tower
	occupied    [GridW][GridH]bool // kule olan kareler (O(1) kontrol)
	enemies     []*Enemy
	projectiles []*Projectile
	effects     []*Effect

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

	mapImage *ebiten.Image // statik harita; bir kez çizilip önbelleğe alınır
}

var _ ebiten.Game = (*Game)(nil) // derleme zamanı arayüz kontrolü

// New, başlangıç durumunda yeni bir oyun oluşturur.
func New() *Game {
	return &Game{
		level:    NewLevel(defaultPath),
		money:    startMoney,
		lives:    startLives,
		selected: TowerArrow,
	}
}

// reset, oyunu baştan başlatır ama önbelleğe alınmış görselleri korur.
func (g *Game) reset() {
	mapImage := g.mapImage
	*g = *New()
	g.mapImage = mapImage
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
	g.showMessage(fmt.Sprintf("Dalga %d basladi!", g.wave))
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
		case e.Escaped:
			g.lives--
		}
	}
	// slices.DeleteFunc yerinde siler ve kalan kuyruğu sıfırlar,
	// böylece silinen işaretçiler çöp toplayıcıya bırakılır.
	g.enemies = slices.DeleteFunc(g.enemies, func(e *Enemy) bool { return !e.Active() })
	g.projectiles = slices.DeleteFunc(g.projectiles, func(p *Projectile) bool { return p.Done })
	g.effects = slices.DeleteFunc(g.effects, (*Effect).Done)
}

func (g *Game) showMessage(s string) {
	g.message = s
	g.messageTimer = messageDuration
}
