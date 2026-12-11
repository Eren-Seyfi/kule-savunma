package game

import (
	"strings"
	"testing"

	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
)

func TestLevelPathTiles(t *testing.T) {
	l := NewLevel(defaultPath)
	// Köşeler ve aradaki kareler yol olmalı, rastgele bir çim karesi olmamalı.
	for _, c := range [][2]int{{0, 2}, {4, 2}, {4, 5}, {4, 7}, {19, 8}} {
		if !l.IsPath(c[0], c[1]) {
			t.Errorf("(%d,%d) yol olmalıydı", c[0], c[1])
		}
	}
	if l.IsPath(0, 0) {
		t.Error("(0,0) yol olmamalıydı")
	}
	if l.IsPath(-1, 2) {
		t.Error("harita dışı kare yol sayılmamalı")
	}
}

func TestEnemyWalksPathAndEscapes(t *testing.T) {
	l := NewLevel(defaultPath)
	e := NewEnemy(l, WaveSpec{EnemyHP: 10, EnemySpeed: 5})
	for range 10_000 {
		if e.Escaped {
			break
		}
		e.Update(l)
	}
	if !e.Escaped {
		t.Fatal("düşman yolun sonuna ulaşmadı")
	}
	if got, want := e.Pos, l.Waypoints[len(l.Waypoints)-1]; got != want {
		t.Fatalf("son konum = %v, beklenen %v", got, want)
	}
}

func TestEnemyHit(t *testing.T) {
	e := &Enemy{HP: 10, MaxHP: 10}
	e.Hit(4)
	if e.Dead || e.HP != 6 {
		t.Fatalf("4 hasardan sonra HP=%v Dead=%v", e.HP, e.Dead)
	}
	e.Hit(100)
	if !e.Dead || e.HP != 0 {
		t.Fatalf("ölümcül vuruştan sonra HP=%v Dead=%v", e.HP, e.Dead)
	}
}

func TestTowerTargetsFurthestEnemyInRange(t *testing.T) {
	tw := NewTower(TowerArrow, 5, 5)
	near := &Enemy{Pos: tw.Pos.Add(geom.Vec{X: 20}), traveled: 100}
	ahead := &Enemy{Pos: tw.Pos.Add(geom.Vec{Y: 40}), traveled: 300}
	outOfRange := &Enemy{Pos: tw.Pos.Add(geom.Vec{X: 500}), traveled: 900}

	p := tw.Update([]*Enemy{near, ahead, outOfRange})
	if p == nil {
		t.Fatal("kule ateş etmedi")
	}
	if p.target != ahead {
		t.Fatal("kule menzildeki en öndeki düşmanı hedeflemeli")
	}
	if tw.Update([]*Enemy{ahead}) != nil {
		t.Fatal("bekleme süresi dolmadan ikinci atış yapılmamalı")
	}
}

func TestCannonSplashDamage(t *testing.T) {
	center := geom.Vec{X: 100, Y: 100}
	target := &Enemy{Pos: center, HP: 100, MaxHP: 100}
	nearby := &Enemy{Pos: center.Add(geom.Vec{X: 20}), HP: 100, MaxHP: 100}
	far := &Enemy{Pos: center.Add(geom.Vec{X: 200}), HP: 100, MaxHP: 100}
	enemies := []*Enemy{target, nearby, far}

	p := newProjectile(center, target, TowerCannon) // hedefin üstünde doğar
	fx := p.Update(enemies)

	if fx == nil || !p.Done {
		t.Fatal("top mermisi patlamalıydı")
	}
	dmg := TowerCannon.Spec().Damage
	if target.HP != 100-dmg || nearby.HP != 100-dmg {
		t.Fatalf("alan içindekiler hasar almalı: hedef=%v yakın=%v", target.HP, nearby.HP)
	}
	if far.HP != 100 {
		t.Fatalf("alan dışındaki hasar almamalı: %v", far.HP)
	}
}

func TestBuildRules(t *testing.T) {
	g := New()
	g.money = 60

	if g.canBuild(0, 2) {
		t.Error("yola kule kurulamamalı")
	}
	if g.canBuild(-1, 0) || g.canBuild(GridW, 0) {
		t.Error("harita dışına kule kurulamamalı")
	}

	g.tryBuild(0, 0)
	if len(g.towers) != 1 || g.money != 10 {
		t.Fatalf("kurulum sonrası kule=%d altın=%d", len(g.towers), g.money)
	}
	if g.canBuild(0, 0) {
		t.Error("dolu kareye kule kurulamamalı")
	}

	g.tryBuild(1, 0) // yetersiz altın
	if len(g.towers) != 1 {
		t.Error("altın yetmezken kule kurulmamalı")
	}
}

func TestWaveLifecycle(t *testing.T) {
	g := New()
	g.startWave()
	spec := waveSpec(1)

	for range spec.Count * spawnInterval {
		g.updateWave()
	}
	if len(g.enemies) != spec.Count || g.toSpawn != 0 {
		t.Fatalf("çıkan düşman=%d kalan=%d, beklenen %d/0", len(g.enemies), g.toSpawn, spec.Count)
	}

	// Hepsini öldür: ödüller verilmeli, dalga bitince bonus eklenmeli.
	before := g.money
	for _, e := range g.enemies {
		e.Hit(e.MaxHP)
	}
	g.removeFinished()
	g.updateWave()

	want := before + spec.Count*spec.Reward + spec.ClearBonus
	if g.waveActive || g.money != want {
		t.Fatalf("waveActive=%v altın=%d, beklenen false/%d", g.waveActive, g.money, want)
	}
}

func TestEscapedEnemyCostsLife(t *testing.T) {
	g := New()
	g.enemies = []*Enemy{{Escaped: true}}
	g.removeFinished()
	if g.lives != startLives-1 || len(g.enemies) != 0 {
		t.Fatalf("can=%d düşman=%d", g.lives, len(g.enemies))
	}
}

func TestTowerMenuListsAllTowers(t *testing.T) {
	menu := New().towerMenu()
	for _, spec := range towerSpecs {
		if !strings.Contains(menu, spec.Name) {
			t.Errorf("menüde %q yok: %q", spec.Name, menu)
		}
	}
	for _, hk := range towerHotkeys {
		if !strings.Contains(menu, "["+hk.label+"]") {
			t.Errorf("menüde [%s] tuşu yok: %q", hk.label, menu)
		}
	}
}

func TestFloorDiv(t *testing.T) {
	for _, tc := range [][3]int{{31, 32, 0}, {32, 32, 1}, {-1, 32, -1}, {-32, 32, -1}, {-33, 32, -2}} {
		if got := floorDiv(tc[0], tc[1]); got != tc[2] {
			t.Errorf("floorDiv(%d,%d)=%d, beklenen %d", tc[0], tc[1], got, tc[2])
		}
	}
}
