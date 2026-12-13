package game

import (
	"testing"

	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
)

func TestHitCreditsDamageAndKill(t *testing.T) {
	tw := NewTower(TowerArrow, 5, 5)
	h := tw.hitFx()
	e := &Enemy{Kind: EnemyLeafbug, HP: 100, MaxHP: 100}
	h.damage = 30
	h.apply(e)
	if tw.Dealt != 30 || tw.Kills != 0 {
		t.Fatalf("30 hasar, 0 öldürme olmalı: %v %d", tw.Dealt, tw.Kills)
	}
	h.damage = 500 // ölüm vuruşu: artan 430 sayılmaz
	h.apply(e)
	if tw.Dealt != 100 || tw.Kills != 1 {
		t.Fatalf("toplam 100 hasar, 1 öldürme olmalı: %v %d", tw.Dealt, tw.Kills)
	}
	h.apply(e) // ölüye vurmak bir şey yazmaz
	if tw.Dealt != 100 || tw.Kills != 1 {
		t.Fatal("ölü düşmana vuruş sayılmamalı")
	}
	s := &Enemy{Kind: EnemyShielded, HP: 100, MaxHP: 100, shield: 1}
	h.damage = 50
	h.apply(s)
	if tw.Dealt != 100 {
		t.Fatal("kalkanın yuttuğu vuruş hasar sayılmamalı")
	}
}

// Zehrin hasarı ve zehirle gelen ölüm, zehri bırakan kuleye yazılır.
func TestPoisonCreditsPoisoner(t *testing.T) {
	l := testLevel()
	tw := NewTower(TowerPoison, 5, 5)
	e := NewEnemy(l, WaveSpec{Kind: EnemyLeafbug, EnemyHP: 10, EnemySpeed: 0.01})
	h := hitFx{poison: 60, poisonTicks: TPS * 3, src: tw}
	h.apply(e)
	for range TPS {
		e.Update(l)
	}
	if !e.Dead || tw.Kills != 1 || tw.Dealt != 10 {
		t.Fatalf("zehir öldürmeli ve kuleye yazılmalı: ölü=%v hasar=%v öldürme=%d", e.Dead, tw.Dealt, tw.Kills)
	}
}

func TestBarracksSoldiersCreditBarracks(t *testing.T) {
	g := playing()
	bar := NewTower(TowerBarracks, 5, 5)
	g.towers = []*Tower{bar}
	g.syncUnits()
	u := g.units[0]
	e := &Enemy{Kind: EnemyLeafbug, Pos: u.Pos.Add(geom.Vec{X: 4}), HP: 5, MaxHP: 5}
	u.Target = e
	u.fight()
	if bar.Dealt != 5 || bar.Kills != 1 {
		t.Fatalf("askerin vuruşu kışlaya yazılmalı: %v %d", bar.Dealt, bar.Kills)
	}
}

func TestTowerStatsIncludeRetiredSorted(t *testing.T) {
	g := playing()
	a, b, c := NewTower(TowerArrow, 1, 1), NewTower(TowerCannon, 2, 1), NewTower(TowerMage, 3, 1)
	a.Dealt, b.Dealt, c.Dealt = 50, 900, 0
	g.towers = []*Tower{a, b, c}
	g.occupied[b.TX][b.TY] = true
	g.removeTower(b) // satılan kule de özette kalır
	es := g.towerStats()
	if len(es) != 2 || es[0].tower != b || !es[0].gone || es[1].tower != a {
		t.Fatalf("hasar verenler çoktan aza, satılan dahil sıralanmalı: %+v", es)
	}
	if d, _ := statsTotals(es); d != 950 {
		t.Fatalf("toplam hasar %v, 950 olmalı", d)
	}
}

func TestFmtAmount(t *testing.T) {
	for v, want := range map[float64]string{0: "0", 950: "950", 12345: "12,3 bin", 2_500_000: "2,5 milyon"} {
		if got := fmtAmount(v); got != want {
			t.Errorf("fmtAmount(%v) = %q, beklenen %q", v, got, want)
		}
	}
}

// Tablo en uzun menüde (duraklatma, 5 düğme) bile ekrana sığmalı; en uzun
// kule adı da hasar sütununa değmemeli.
func TestStatsTableFits(t *testing.T) {
	inLanguages(t, func(t *testing.T) {
		g := playing()
		g.screen = screenPaused
		top := statsTableTop(len(g.buttons()), 0)
		if bottom := top + statsPad*2 + statsRowH*(statsRows+2); bottom > ScreenHeight {
			t.Fatalf("tablo ekrandan taşıyor: %d > %d", bottom, ScreenHeight)
		}
		room := float64(statsDealtX - statsPad - 12)
		for k := range towerKindCount {
			for b := range branchCount {
				name := k.Branch(b).Name + " (yok)"
				if w := textW(name) + textW("999,9 milyon"); w > room {
					t.Errorf("%q hasar sütununa değiyor (%.0f > %.0f)", name, w, room)
				}
			}
		}
	})
}
