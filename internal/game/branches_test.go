package game

import (
	"image"
	"reflect"
	"testing"

	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
)

func textW(s string) float64 {
	w, _ := text.Measure(s, uiFace, 0)
	return w * textBody
}

// Her kulenin iki dalı var, ikisi de III. seviyeyi değiştiriyor ve
// birbirinden farklı; yazıları kartlara ve panele sığıyor.
func TestEveryTowerHasTwoDistinctBranches(t *testing.T) {
	for k := range towerKindCount {
		base := k.Spec().Levels[maxLevel-1]
		a, b := branchStats(k, 0), branchStats(k, 1)
		name := k.Spec().Name
		if reflect.DeepEqual(a, base) || reflect.DeepEqual(b, base) || reflect.DeepEqual(a, b) {
			t.Errorf("%s: dallar III. seviyeyi değiştirmeli ve birbirinden farklı olmalı", name)
		}
		for i := range branchCount {
			br := k.Branch(i)
			if br.Name == "" || br.Desc == "" {
				t.Errorf("%s: %d. dalın adı ya da açıklaması yok", name, i+1)
			}
			if w := textW("2: " + br.Name); w > branchCardW-8 {
				t.Errorf("%s/%s: kart başlığı taşıyor (%.0f)", name, br.Name, w)
			}
			if w := textW(br.Desc); w > branchCardW-8 {
				t.Errorf("%s/%s: açıklama taşıyor (%.0f)", name, br.Name, w)
			}
			// Panel başlığı Menü düğmesine, değer satırı sütuna sığmalı.
			if w := textW(br.Name + "  %100"); w > ScreenWidth-110-panelPad-col3X {
				t.Errorf("%s/%s: panel başlığı taşıyor (%.0f)", name, br.Name, w)
			}
			if w := textW(statLine(k, branchStats(k, i))); w > colW {
				t.Errorf("%s/%s: değer satırı taşıyor (%.0f)", name, br.Name, w)
			}
			s := branchStats(k, i)
			if s.Cooldown < 0 || s.Damage < 0 || (k.Spec().Attack != attackNone && k.Spec().Attack != attackUnits && s.Cooldown == 0) {
				t.Errorf("%s/%s: geçersiz değer %+v", name, br.Name, s)
			}
		}
	}
}

func TestBranchCardsStayOnScreen(t *testing.T) {
	screen := image.Rect(0, 0, ScreenWidth, hudTop)
	for _, tile := range [][2]int{{0, 0}, {GridW - 1, 0}, {0, GridH - 1}, {GridW - 1, GridH - 1}, {9, 5}} {
		tw := NewTower(TowerArrow, tile[0], tile[1])
		rs := branchCardRects(tw)
		for _, r := range rs {
			if !r.In(screen) {
				t.Errorf("karo %v: dal kartı %v haritadan taşıyor", tile, r)
			}
			if r.Overlaps(targetButtonRect(tw)) {
				t.Errorf("karo %v: dal kartı hedef düğmesiyle çakışıyor", tile)
			}
		}
		if rs[0].Overlaps(rs[1]) {
			t.Error("iki kart üst üste binmemeli")
		}
	}
}

// II. seviyede Yükselt kartları açar ama para düşmez; vazgeçmek de
// düşürmez; dal seçmek bedeli öder ve dalı kuleye yazar.
func TestBranchChoiceFlow(t *testing.T) {
	g := playing()
	g.money = 10_000
	tw := NewTower(TowerCannon, 3, 3)
	tw.Level = 1
	g.towers = []*Tower{tw}
	g.selected = tw
	g.upgradeSelected()
	if !g.branchPick || g.money != 10_000 || tw.Busy() {
		t.Fatal("Yükselt dal kartlarını açmalı, para düşmemeli")
	}
	if len(g.branchButtons()) != branchCount {
		t.Fatal("iki dal kartı görünmeli")
	}
	g.cancel()
	if g.branchPick || g.selected != tw {
		t.Fatal("sağ tık önce kartları kapatmalı, kule seçili kalmalı")
	}
	g.upgradeSelected()
	g.upgradeSelectedBranch(1)
	if g.branchPick || !tw.Upgrading() || tw.Branch != 1 || g.money != 10_000-tw.Kind.Spec().Levels[2].Cost {
		t.Fatal("dal seçmek yükseltmeyi başlatmalı ve bedeli ödemeli")
	}
	finishWork(g, tw)
	if tw.Level != 2 || tw.BranchName() != "Katran" || tw.Stats().Slow == 0 {
		t.Fatalf("Mancınık Katran olmalı: %q %+v", tw.BranchName(), tw.Stats())
	}
}

// Dalların getirdiği etkiler, eskiden o saldırının taşımadığı etkiler:
// alan yavaşlatması, delen zehir, donduran dalga ve zincir, totem aurası.
func TestBranchEffectsApply(t *testing.T) {
	enemy := func(at geom.Vec) *Enemy {
		return &Enemy{Kind: EnemyLeafbug, Pos: at, HP: 1e6, MaxHP: 1e6, Speed: 1}
	}
	tower := func(k TowerKind, b int) *Tower {
		tw := NewTower(k, 5, 5)
		tw.Level, tw.Branch = 2, b
		return tw
	}
	near := func(tw *Tower) geom.Vec { return tw.Pos.Add(geom.Vec{X: TileSize}) }

	// Katran: mancınığın alan hasarı yavaşlatır.
	tw := tower(TowerCannon, 1)
	e := enemy(near(tw))
	p, _ := tw.Update([]*Enemy{e})
	for !p.Done {
		p.Update([]*Enemy{e})
	}
	if !e.Slowed() {
		t.Error("Katran vurduğunu yavaşlatmalı")
	}

	// Zehirli Kazık: balista deldiğini zehirler.
	tw = tower(TowerBallista, 1)
	e = enemy(near(tw))
	p, _ = tw.Update([]*Enemy{e})
	for !p.Done {
		p.Update([]*Enemy{e})
	}
	if !e.Poisoned() {
		t.Error("Zehirli Kazık deldiğini zehirlemeli")
	}

	// Buz Dalgası: şok dalgası dondurur.
	tw = tower(TowerShock, 0)
	e = enemy(near(tw))
	tw.Update([]*Enemy{e})
	if !e.Frozen() {
		t.Error("Buz Dalgası dondurmalı")
	}

	// Yıldırım: zincir sersemletir.
	tw = tower(TowerTesla, 1)
	e = enemy(near(tw))
	tw.Update([]*Enemy{e})
	if !e.Frozen() {
		t.Error("Yıldırım sersemletmeli")
	}

	// Sis Totemi: yakındaki düşmanı yavaşlatır; Savaş Totemi yavaşlatmaz.
	for b, want := range []bool{false, true} {
		g := playing()
		totem := tower(TowerTotem, b)
		e := enemy(near(totem))
		g.towers, g.enemies = []*Tower{totem}, []*Enemy{e}
		g.applyTotems()
		if e.Slowed() != want {
			t.Errorf("%s yavaşlatma = %v, beklenen %v", totem.BranchName(), e.Slowed(), want)
		}
	}

	// Akıncılar: kışla 4 asker çıkarır.
	g := playing()
	bar := tower(TowerBarracks, 1)
	g.towers = []*Tower{bar}
	g.syncUnits()
	if len(g.units) != 4 {
		t.Errorf("Akıncılar 4 asker çıkarmalı, %d", len(g.units))
	}
}
