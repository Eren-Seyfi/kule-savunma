package game

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
)

func TestTargetModes(t *testing.T) {
	tw := NewTower(TowerArrow, 5, 5)
	front := &Enemy{Kind: EnemyLeafbug, Pos: tw.Pos.Add(geom.Vec{X: 2 * TileSize}), HP: 50, traveled: 900}
	tank := &Enemy{Kind: EnemyLeafbug, Pos: tw.Pos.Add(geom.Vec{X: 2.5 * TileSize}), HP: 800, traveled: 500}
	back := &Enemy{Kind: EnemyLeafbug, Pos: tw.Pos.Add(geom.Vec{Y: 1.5 * TileSize}), HP: 100, traveled: 100}
	near := &Enemy{Kind: EnemyLeafbug, Pos: tw.Pos.Add(geom.Vec{X: TileSize / 2}), HP: 100, traveled: 300}
	all := []*Enemy{front, tank, back, near}
	for mode, want := range map[targetMode]*Enemy{
		targetFirst: front, targetStrongest: tank, targetLast: back, targetClosest: near,
	} {
		if got := tw.findTarget(all, 10*TileSize, mode); got != want {
			t.Errorf("%s: yanlış hedef (can %v)", mode, got.HP)
		}
	}
}

func TestTowerTargetStartsFromSpecAndCycles(t *testing.T) {
	if NewTower(TowerSniper, 0, 0).Target != targetStrongest || NewTower(TowerArrow, 0, 0).Target != targetFirst {
		t.Fatal("kule türünün varsayılan hedeflemesiyle başlamalı")
	}
	tw := NewTower(TowerArrow, 0, 0)
	seen := map[targetMode]bool{}
	for range targetModeCount {
		seen[tw.Target] = true
		tw.CycleTarget()
	}
	if len(seen) != int(targetModeCount) || tw.Target != targetFirst {
		t.Fatalf("düğme bütün modları gezip başa dönmeli: %v", seen)
	}
	for _, k := range []TowerKind{TowerTotem, TowerBarracks, TowerShock} {
		if k.CanRetarget() {
			t.Errorf("%s hedef seçmemeli", k.Spec().Name)
		}
	}
}

func TestTargetButtonFitsOnMap(t *testing.T) {
	inLanguages(t, func(t *testing.T) {
		for m := range targetModeCount {
			if w, _ := text.Measure(targetButtonLabel(m), uiFace, 0); w*textBody > targetBtnW-8 {
				t.Errorf("%q taşıyor", targetButtonLabel(m))
			}
		}
		for _, tile := range [][2]int{{0, 0}, {GridW - 1, 0}, {0, GridH - 1}, {GridW - 1, GridH - 1}, {9, 5}} {
			r := targetButtonRect(NewTower(TowerArrow, tile[0], tile[1]))
			if r.Min.X < 0 || r.Min.Y < 0 || r.Max.X > ScreenWidth || r.Max.Y > hudTop {
				t.Errorf("karo %v: hedef düğmesi %v haritadan taşıyor", tile, r)
			}
		}
	})
}

// Önizlemenin her giriş için söylediği sayı, gerçekten o girişten çıkan
// düşman sayısıyla aynı olmalı; ikinci dalgada (rota sayacı kaymışken) de.
func TestEntryCountsMatchSpawning(t *testing.T) {
	g := New(nil)
	g.loadMap(4) // Buzul Tepeleri: birden çok giriş
	for wave := 1; wave <= 2; wave++ {
		w := g.waveFor(g.wave + 1)
		want := entryCounts(g.level, w, g.spawned)
		g.startWave()
		g.waveSpec.Count = w.Count
		got := map[gate]int{}
		before := len(g.enemies)
		for g.toSpawn > 0 {
			g.step()
		}
		for _, e := range g.enemies[before:] {
			in, _ := routeGates(g.level.Routes[e.route])
			got[in]++
		}
		for gt, n := range want {
			if got[gt] != n {
				t.Fatalf("dalga %d, giriş %v: önizleme %d, çıkan %d", wave, gt.pos, n, got[gt])
			}
		}
		g.enemies, g.waveActive = nil, false
		g.wave = wave
	}
}

func TestStarsFor(t *testing.T) {
	for _, c := range []struct{ lost, start, want int }{
		{0, 20, 3}, {1, 20, 2}, {10, 20, 2}, {11, 20, 1}, {19, 20, 1}, {0, 999, 3}, {-3, 20, 3},
	} {
		if got := starsFor(c.lost, c.start); got != c.want {
			t.Errorf("starsFor(%d, %d) = %d, beklenen %d", c.lost, c.start, got, c.want)
		}
	}
}
