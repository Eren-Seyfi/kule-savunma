package game

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
)

// groundEnemy, çok canlı ama askere zayıf vuran (vuruş MaxHP'ye göre) bir yer düşmanı.
func groundEnemy(at geom.Vec, hp float64) *Enemy {
	return &Enemy{Kind: EnemyLeafbug, Pos: at, HP: hp, MaxHP: 100}
}

func TestHeroStartsOnPath(t *testing.T) {
	for i := range maps {
		g := New(nil)
		g.loadMap(i)
		p := g.hero.Pos.Sub(geom.Vec{Y: unitIdleOffsetY})
		if !g.level.IsPath(floorDiv(int(p.X), TileSize), floorDiv(int(p.Y), TileSize)) {
			t.Errorf("%s: kahraman yolda başlamıyor (%v)", maps[i].Name, g.hero.Pos)
		}
	}
}

func TestHeroBlocksFightsAndLevelsUp(t *testing.T) {
	h := newHero(geom.Vec{X: 300, Y: 300})
	e := groundEnemy(h.Pos.Add(geom.Vec{X: 10}), 1e6)
	for range 10 * TPS {
		h.Update([]*Enemy{e})
	}
	if e.blocker != &h.Unit || !e.Blocked() {
		t.Fatal("kahraman yer düşmanını durdurmalı")
	}
	if h.dealt <= 0 || e.HP >= 1e6 {
		t.Fatal("kahraman vurmalı ve deneyim kazanmalı")
	}
	h.dealt = heroLevels[2].XP
	h.Update(nil)
	if h.Level != 2 || h.MaxHP != heroLevels[2].HP || h.damage != heroLevels[2].Damage {
		t.Fatalf("deneyim yetince 3. seviyeye çıkmalı: seviye %d", h.Level+1)
	}
	h.dealt = 1e9
	h.Update(nil)
	if h.Level != heroMaxLevel-1 || h.XPProgress() != 1 {
		t.Fatal("son seviyede durmalı")
	}
}

func TestHeroHitsBossesWithoutBlocking(t *testing.T) {
	h := newHero(geom.Vec{X: 300, Y: 300})
	boss := &Enemy{Kind: EnemyBoss, Pos: h.Pos.Add(geom.Vec{X: 10}), HP: 1e6, MaxHP: 1e6}
	for range 3 * TPS {
		h.Update([]*Enemy{boss})
	}
	if boss.HP >= 1e6 {
		t.Fatal("kahraman bossa vurmalı")
	}
	if boss.blocker != nil {
		t.Fatal("boss durdurulmamalı")
	}
	u := &Unit{HP: 1, MaxHP: 1}
	if u.canFight(boss) {
		t.Fatal("sıradan asker bossla dövüşmemeli")
	}
}

func TestHeroAbility(t *testing.T) {
	g := playing()
	g.hero = newHero(geom.Vec{X: 300, Y: 300})
	near := groundEnemy(g.hero.Pos.Add(geom.Vec{X: TileSize}), 1e6)
	flyer := &Enemy{Kind: EnemyVoidButterfly, Pos: g.hero.Pos.Add(geom.Vec{Y: TileSize}), HP: 1e6, MaxHP: 1e6}
	far := groundEnemy(g.hero.Pos.Add(geom.Vec{X: 3 * TileSize}), 1e6)
	g.enemies = []*Enemy{near, flyer, far}
	g.useHeroAbility()
	dmg := heroLevels[0].Ability
	if near.HP != 1e6-dmg || flyer.HP >= 1e6 || far.HP != 1e6 {
		t.Fatalf("fırtına sadece yakındakileri vurmalı: %v %v %v", near.HP, flyer.HP, far.HP)
	}
	if !near.Frozen() || flyer.Frozen() {
		t.Fatal("yer düşmanı donmalı, uçan donmamalı")
	}
	if g.hero.AbilityReady() || g.heroAbilityButton().enabled {
		t.Fatal("yetenek beklemeye girmeli")
	}
	g.useHeroAbility()
	if near.HP != 1e6-dmg {
		t.Fatal("beklerken yetenek ikinci kez çalışmamalı")
	}
}

func TestHeroDiesAndRespawnsAtRally(t *testing.T) {
	h := newHero(geom.Vec{X: 300, Y: 300})
	dest := geom.Vec{X: 500, Y: 300}
	h.moveTo(dest)
	h.HP = 0
	for range heroRespawn - 1 {
		h.Update(nil)
	}
	if !h.Dead() || h.RespawnIn() != 1 {
		t.Fatalf("kahraman %d tick sonra dirilmeli", heroRespawn)
	}
	h.Update(nil)
	if h.Dead() || h.HP != h.MaxHP || h.Pos != dest {
		t.Fatal("kahraman gönderildiği yerde tam canla dirilmeli")
	}
}

func TestHeroOrderAndSelection(t *testing.T) {
	g := New(nil)
	g.loadMap(0)
	h := g.hero
	hx, hy := int(h.Pos.X), int(h.Pos.Y)-12
	if !g.heroAt(hx, hy) {
		t.Fatal("kahramana tıklama onu bulmalı")
	}
	g.selectHero()
	if !g.heroSelected {
		t.Fatal("kahraman seçilmeli")
	}
	// Yolun başka bir noktasına gönder: kahraman yürüyüp oraya varmalı.
	target := g.level.Routes[0].Waypoints[1]
	g.orderHero(target)
	want, _ := g.deployPoint(target)
	for range 60 * TPS {
		g.updateHero()
	}
	if h.Pos.Dist(want) > 1 {
		t.Fatalf("kahraman %v noktasına varmalı, %v", want, h.Pos)
	}
	g.clickTile(0, 0)
	if g.heroSelected {
		t.Fatal("haritaya tıklama kahraman seçimini kaldırmalı")
	}
}

func TestHUDButtonsFitFirstColumn(t *testing.T) {
	inLanguages(t, func(t *testing.T) {
		shop, rein, hero := itemShopButtonRect(), reinforceButtonRect(), heroButtonRect()
		if shop.Overlaps(rein) || rein.Overlaps(hero) || hero.Max.X > col2X-panelPad {
			t.Fatalf("düğmeler çakışıyor ya da taşıyor: %v %v %v", shop, rein, hero)
		}
		for _, l := range []string{"Kahraman [H]", "Ölü 15 sn"} {
			if w, _ := text.Measure(l, uiFace, 0); w*textBody > float64(hero.Dx()-8) {
				t.Errorf("%q taşıyor", l)
			}
		}
		if w, _ := text.Measure("Mağaza [M]", uiFace, 0); w*textBody > float64(shop.Dx()-8) {
			t.Error("mağaza yazısı taşıyor")
		}
	})
}
