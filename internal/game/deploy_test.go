package game

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
)

// pathAndField, haritada bir yol karosunun ortası ve çevresinde hiç yol
// olmayan (askerin inemeyeceği) bir karonun ortası.
func pathAndField(t *testing.T, g *Game) (path, field geom.Vec) {
	t.Helper()
	var okPath, okField bool
	for x := 1; x < GridW-1; x++ {
		for y := 1; y < GridH-1; y++ {
			if g.level.IsPath(x, y) && !okPath {
				path, okPath = tileCenter(x, y), true
			}
			clear := true
			for dx := -1; dx <= 1; dx++ {
				for dy := -1; dy <= 1; dy++ {
					clear = clear && !g.level.IsPath(x+dx, y+dy)
				}
			}
			if clear && !okField {
				field, okField = tileCenter(x, y), true
			}
		}
	}
	if !okPath || !okField {
		t.Fatal("haritada yol ya da boş alan bulunamadı")
	}
	return path, field
}

func freeUnits(g *Game) []*Unit {
	var us []*Unit
	for _, u := range g.units {
		if u.Tower == nil {
			us = append(us, u)
		}
	}
	return us
}

func TestReinforcementLandsOnPathAndLeaves(t *testing.T) {
	g := playing()
	g.wave = 3
	path, field := pathAndField(t, g)

	g.startReinforce()
	if !g.aiming || !g.aimReinforce {
		t.Fatal("takviye düğmesi nişan almaya başlamalı")
	}
	g.aimClick(field)
	if !g.aiming || len(g.units) != 0 {
		t.Fatal("yoldan uzağa asker inmemeli, nişan sürmeli")
	}
	g.aimClick(path)
	us := freeUnits(g)
	if g.aiming || len(us) != reinforceCount {
		t.Fatalf("nişan %v, %d asker indi (beklenen %d)", g.aiming, len(us), reinforceCount)
	}
	for _, u := range us {
		if u.Pos.Dist(path) > TileSize {
			t.Errorf("asker yoldan uzağa indi: %v", u.Pos)
		}
		if u.MaxHP <= reinforceHP || u.hitDamage() <= reinforceDmg {
			t.Error("takviye dalgayla güçlenmeli")
		}
	}
	if g.reinforceIn != reinforceCooldown {
		t.Fatalf("bekleme = %d, beklenen %d", g.reinforceIn, reinforceCooldown)
	}
	g.startReinforce()
	if g.aiming || g.reinforceButton().enabled {
		t.Fatal("bekleme sürerken takviye çağrılmamalı")
	}

	for range reinforceLife + 1 {
		g.updateUnits()
	}
	g.syncUnits()
	if len(g.units) != 0 {
		t.Fatalf("süresi dolan takviye gitmeli, %d asker kaldı", len(g.units))
	}
}

func TestFreeUnitsDoNotRespawn(t *testing.T) {
	g := playing()
	path, _ := pathAndField(t, g)
	g.deploy(path, 1, 100, 10, 0, 0)
	g.units[0].HP = 0
	for range corpseTicks + 2 {
		g.updateUnits()
	}
	g.syncUnits()
	if len(g.units) != 0 {
		t.Fatal("ölen elle konuşlandırılmış asker geri gelmemeli")
	}
}

func TestMercIsBoughtPlacedAndFights(t *testing.T) {
	g := playing()
	g.money = 1000
	path, field := pathAndField(t, g)
	price := g.itemPrice(itemMerc)

	g.buyItem(itemMerc)
	if !g.aiming || g.money != 1000 {
		t.Fatal("paralı asker seçilince nişan alınmalı, bedel ödenmemeli")
	}
	g.aimClick(field)
	if !g.aiming || g.money != 1000 {
		t.Fatal("yoldan uzağa tıklayınca bedel ödenmemeli, nişan sürmeli")
	}
	g.aimClick(path)
	us := freeUnits(g)
	if g.aiming || len(us) != 1 || g.money != 1000-price {
		t.Fatalf("nişan %v, %d asker, altın %d (beklenen %d)", g.aiming, len(us), g.money, 1000-price)
	}
	merc := us[0]
	if merc.Look() < 2 || merc.life != 0 {
		t.Error("paralı asker kalıcı bir şövalye olmalı")
	}
	if g.itemPrice(itemMerc) <= price {
		t.Error("paralı asker her alışta pahalanmalı")
	}

	e := NewEnemy(g.level, waveSpecOf(3, EnemyOrc))
	e.Pos = merc.Pos.Add(geom.Vec{X: 10})
	g.enemies = []*Enemy{e}
	g.updateUnits()
	if merc.Target != e {
		t.Fatal("paralı asker yanındaki düşmana saldırmalı")
	}
	for range TPS {
		g.updateUnits()
	}
	if e.HP >= e.MaxHP {
		t.Fatal("paralı asker düşmanı yaralamalı")
	}
}

func TestReinforceButtonFitsColumn(t *testing.T) {
	inLanguages(t, func(t *testing.T) {
		g := playing()
		r := reinforceButtonRect()
		if r.Overlaps(itemShopButtonRect()) || r.Max.X > col2X-panelPad || r.Max.Y > ScreenHeight {
			t.Fatalf("takviye düğmesi %v sütuna sığmalı, mağazayla çakışmamalı", r)
		}
		for _, label := range []string{"Takviye [T]", "Takviye 20 sn"} {
			if w, _ := text.Measure(label, uiFace, 0); w*textBody > float64(r.Dx()-8) {
				t.Errorf("%q taşıyor: %.0f > %d", label, w*textBody, r.Dx()-8)
			}
		}
		g.reinforceIn = 1
		if g.reinforceButton().enabled {
			t.Fatal("beklerken düğme kapalı olmalı")
		}
		g.testMode = true
		if !g.reinforceButton().enabled {
			t.Fatal("test modunda takviye beklemesiz olmalı")
		}
	})
}
