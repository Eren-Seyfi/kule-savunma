package game

import (
	"fmt"
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
	"github.com/Eren-Seyfi/kule-savunma/internal/save"
)

// Yerdeki ganimet tıklanınca hemen, tıklanmazsa lootLife sonra
// kendiliğinden toplanır; hiçbiri kaybolmaz.
func TestLootIsClickedOrAutoCollected(t *testing.T) {
	g := playing()
	g.money = 0
	g.addLoot(lootGold, geom.Vec{X: 300, Y: 300}, 7, 0)
	g.addLoot(lootSilver, geom.Vec{X: 600, Y: 300}, 3, 0)
	clicked := g.loot[0]
	if !g.pickLootAt(int(clicked.Pos.X), int(clicked.Pos.Y-10)) {
		t.Fatal("tıklanan para toplanmadı")
	}
	if g.money != 7 {
		t.Fatalf("tıklayınca altın %d, beklenen 7", g.money)
	}
	if g.pickLootAt(int(clicked.Pos.X), int(clicked.Pos.Y-10)) {
		t.Fatal("aynı para iki kez toplandı")
	}
	for range lootLife {
		g.step()
	}
	if g.money != 10 {
		t.Fatalf("kendiliğinden toplanınca altın %d, beklenen 10", g.money)
	}
	if len(g.loot) != 0 {
		t.Fatalf("toplanan ganimet yerde kaldı: %d", len(g.loot))
	}
}

// Sandık toplanınca açılma animasyonu bitene dek yerde kalır ama altını
// hemen verir.
func TestChestOpensThenDisappears(t *testing.T) {
	g := playing()
	g.money = 0
	g.addLoot(lootChestWood, geom.Vec{X: 300, Y: 300}, 40, 0)
	g.collectLoot(g.loot[0])
	if g.money != 40 || len(g.loot) != 1 {
		t.Fatalf("altın %d, yerde %d ganimet", g.money, len(g.loot))
	}
	for range chestOpenTicks {
		g.step()
	}
	if len(g.loot) != 0 {
		t.Fatal("açılan sandık kalkmadı")
	}
}

// Bölüm sonu bossu elmaslı altın sandık bırakır; elmas ilerlemeye
// yazılır. Test modunda sandıktan elmas çıkmaz.
func TestChapterBossDropsGemChest(t *testing.T) {
	for _, test := range []bool{false, true} {
		g := New(nil)
		g.SetTestMode(test)
		g.loadMap(0)
		boss := NewEnemy(g.level, bossWaveSpec(10, EnemyBossLeaf))
		boss.Dead = true
		g.enemies = []*Enemy{boss}
		g.removeFinished()
		if len(g.loot) != 1 || g.loot[0].Kind != lootChestGold {
			t.Fatalf("test=%v: bossun ganimeti %v", test, g.loot)
		}
		gems := g.progress.Gems
		g.collectLoot(g.loot[0])
		got := g.progress.Gems - gems
		if test && got != 0 {
			t.Errorf("test modunda sandıktan %d elmas çıktı", got)
		}
		if !test && got <= 0 {
			t.Error("bossun sandığından elmas çıkmadı")
		}
	}
}

// Şans, haritanın tohumundan gelir: aynı oyun aynı ganimeti verir. Çok
// düşman ölünce para ve sandık düşer ama her düşman bir şey düşürmez.
func TestLootDropsAreDeterministicAndRare(t *testing.T) {
	drops := func() []lootKind {
		g := playing()
		g.loadMap(0)
		var kinds []lootKind
		for range 400 {
			e := NewEnemy(g.level, waveSpecOf(3, EnemyLeafbug))
			g.dropLoot(e)
		}
		for _, l := range g.loot {
			kinds = append(kinds, l.Kind)
		}
		return kinds
	}
	a, b := drops(), drops()
	if len(a) != len(b) {
		t.Fatalf("aynı tohum farklı ganimet verdi: %d / %d", len(a), len(b))
	}
	coins, chests := 0, 0
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("%d. ganimet farklı", i)
		}
		if a[i].chest() {
			chests++
		} else {
			coins++
		}
	}
	if coins < 40 || coins > 140 || chests == 0 || chests > 30 {
		t.Fatalf("400 düşmandan %d para, %d sandık düştü", coins, chests)
	}
}

// Şanslı Sandık güçlendirmesi sandık sayısını artırır.
func TestLuckPerkRaisesChestRate(t *testing.T) {
	count := func(luck int) int {
		g := playing()
		g.loadMap(0)
		g.progress.Perks = map[string]int{perkSpecs[perkLuck].ID: luck}
		n := 0
		for range 2000 {
			g.dropLoot(NewEnemy(g.level, waveSpecOf(3, EnemyLeafbug)))
		}
		for _, l := range g.loot {
			if l.Kind.chest() {
				n++
			}
		}
		return n
	}
	if base, lucky := count(0), count(3); lucky <= base*3/2 {
		t.Fatalf("şans perk'i sandığı artırmadı: %d → %d", base, lucky)
	}
}

// Bölüm kazanılınca yerde kalan ganimet toplanır.
func TestVictoryCollectsLeftoverLoot(t *testing.T) {
	g := New(nil)
	g.loadMap(0)
	g.lives = 20
	g.wave = maps[0].Waves - 1
	g.startWave()
	g.toSpawn = 0
	g.addLoot(lootChestGold, geom.Vec{X: 300, Y: 300}, 50, 2)
	gems := g.progress.Gems
	g.step()
	if g.screen != screenVictory {
		t.Fatal("bölüm kazanılmadı")
	}
	if !g.loot[0].taken || g.progress.Gems < gems+2 {
		t.Fatal("zaferde yerdeki sandık toplanmadı")
	}
}

// Bomba fareyle atılır: seçince nişan alınır (bedel henüz ödenmez),
// tıklanan yerin çevresindekiler canından pay kaybeder, boss daha az;
// alanın dışındakilere dokunmaz. Vazgeçmek bedava, bedel her atışta artar.
func TestItemShopBombIsThrown(t *testing.T) {
	g := playing()
	g.money = 1000
	near := NewEnemy(g.level, waveSpecOf(3, EnemyOrc))
	boss := NewEnemy(g.level, waveSpecOf(3, EnemyBoss))
	far := NewEnemy(g.level, waveSpecOf(3, EnemyOrc))
	boss.Pos = near.Pos.Add(geom.Vec{X: 20})
	far.Pos = near.Pos.Add(geom.Vec{X: bombRadius * 3})
	g.enemies = []*Enemy{near, boss, far}

	g.buyItem(itemBomb)
	if !g.aiming || g.money != 1000 {
		t.Fatalf("nişan %v, altın %d: bomba seçilince bedel ödenmemeli", g.aiming, g.money)
	}
	if !g.cancel() || g.aiming || g.money != 1000 {
		t.Fatal("sağ tık nişanı bedavaya iptal etmeli")
	}

	g.buyItem(itemBomb)
	price := g.itemPrice(itemBomb)
	g.throwItem(near.HitPos())
	if g.aiming || g.money != 1000-price {
		t.Fatalf("atıştan sonra nişan %v, altın %d (beklenen %d)", g.aiming, g.money, 1000-price)
	}
	if lost := 1 - near.HP/near.MaxHP; lost < bombShare-1e-9 {
		t.Errorf("alandaki zırhlı ork canının %%%.0f'ini kaybetti", lost*100)
	}
	if lost := 1 - boss.HP/boss.MaxHP; lost <= 0 || lost > bombBossShare+1e-9 {
		t.Errorf("boss canının %%%.0f'ini kaybetti", lost*100)
	}
	if far.HP != far.MaxHP {
		t.Error("alanın dışındaki düşman hasar aldı")
	}
	if g.itemPrice(itemBomb) <= price {
		t.Error("bomba ikinci atışta pahalanmadı")
	}
}

func TestItemShopFreezePotionHorn(t *testing.T) {
	g := playing()
	g.money = 1000
	e := NewEnemy(g.level, waveSpecOf(3, EnemyLeafbug))
	g.enemies = []*Enemy{e}
	g.buyItem(itemFreeze)
	g.throwItem(e.HitPos().Add(geom.Vec{X: freezeRadius - 4}))
	if !e.Frozen() {
		t.Error("buz fırtınası alanın kenarındaki düşmanı dondurmadı")
	}

	lives := g.lives
	g.buyItem(itemPotion)
	if g.lives != lives+potionLives {
		t.Errorf("can %d, beklenen %d", g.lives, lives+potionLives)
	}

	g.money = 10000
	g.tryBuild(TowerArrow, 0, 0)
	tower := g.towers[0]
	g.buyItem(itemHorn)
	g.applyTotems()
	if tower.Buff() != hornBuff {
		t.Fatalf("savaş borusuyla güç +%v, beklenen +%v", tower.Buff(), hornBuff)
	}
	if g.itemUsable(itemHorn) {
		t.Error("borusu çalarken yeni boru alınabildi")
	}
	g.enemies = nil
	for range hornTicks {
		g.step()
	}
	g.applyTotems()
	if tower.Buff() != 0 {
		t.Fatal("savaş borusunun etkisi bitmedi")
	}
}

// Mağaza penceresi haritanın içinde kalır, yazıları satırlarına sığar ve
// açıkken düğmeler üst üste binmez.
func TestItemShopFits(t *testing.T) {
	inLanguages(t, func(t *testing.T) {
		r := itemShopRect()
		if !r.In(image.Rect(0, 0, ScreenWidth, hudTop)) {
			t.Fatalf("mağaza penceresi haritadan taşıyor: %v", r)
		}
		for k := range itemKindCount {
			row := itemRowRect(k)
			w, _ := text.Measure(itemSpecs[k].Desc, uiFace, 0)
			if got := 58 + w*textBody + 10; got > float64(row.Dx()) {
				t.Errorf("%s: açıklama %.0f piksel, satır %d", itemSpecs[k].Name, got, row.Dx())
			}
		}
		g := playing()
		g.money = 1000
		g.toggleItemShop()
		bs := g.buttons()
		for i, a := range bs {
			for _, b := range bs[i+1:] {
				if a.rect.Overlaps(b.rect) {
					t.Errorf("%q ile %q üst üste", a.label, b.label)
				}
			}
		}
		// Haritaya tıklamak mağazayı kapatır.
		g.clickTile(10, 2)
		if g.itemShopOpen {
			t.Error("haritaya tıklayınca mağaza kapanmadı")
		}
	})
}

// Hazine odası: elmasla alınır, kaydedilir, oyun başında uygulanır ama
// test haritasında geçmez.
func TestPerksAreBoughtAndApplied(t *testing.T) {
	g := New(nil)
	saved := 0
	g.UseProgress(g.progress, func(save.Progress) error { saved++; return nil })
	g.progress.Gems = 1000
	g.openPerks(screenMenu)
	g.buyPerk(perkTreasure)
	g.buyPerk(perkWalls)
	g.buyPerk(perkWalls)
	if saved != 3 || g.perkLevel(perkWalls) != 2 {
		t.Fatalf("kayıt %d kez yazıldı, Surlar seviyesi %d", saved, g.perkLevel(perkWalls))
	}
	if want := 1000 - perkSpecs[perkTreasure].Prices[0] - perkSpecs[perkWalls].Prices[0] - perkSpecs[perkWalls].Prices[1]; g.progress.Gems != want {
		t.Fatalf("elmas %d, beklenen %d", g.progress.Gems, want)
	}
	g.loadMap(0)
	if g.money != maps[0].StartMoney+perkTreasureStep || g.lives != startLives+2*perkWallsStep {
		t.Fatalf("altın %d, can %d", g.money, g.lives)
	}
	g.loadMap(testMapIndex) // test modu kapalı: test haritasında güçlendirme geçmez
	if g.money != testMap.StartMoney || g.lives != testMap.StartLives {
		t.Fatal("test haritasında güçlendirme geçti")
	}
	for range 3 {
		g.buyPerk(perkTreasure)
	}
	if g.perkLevel(perkTreasure) != perkTreasure.maxLevel() || g.perkPrice(perkTreasure) != 0 {
		t.Fatal("güçlendirme en üst seviyede durmadı")
	}
}

// Hazine odası ve gelişim ağacı ekranlarında düğmeler ekrana sığar,
// kartların yazıları kartın içinde kalır.
func TestPerkScreenFits(t *testing.T) {
	inLanguages(t, func(t *testing.T) {
		g := New(nil)
		for _, sc := range []Screen{screenPerks, screenShop} {
			g.screen = sc
			bs := g.buttons()
			for i, a := range bs {
				if !a.rect.In(image.Rect(0, 0, ScreenWidth, ScreenHeight)) {
					t.Errorf("ekran %d: %q ekran dışında: %v", sc, a.label, a.rect)
				}
				for _, b := range bs[i+1:] {
					if a.rect.Overlaps(b.rect) {
						t.Errorf("ekran %d: %q ile %q üst üste", sc, a.label, b.label)
					}
				}
			}
		}
		for k := range perkKindCount {
			spec := perkSpecs[k]
			for lvl := 1; lvl <= k.maxLevel(); lvl++ {
				w, _ := text.Measure("Sonraki: "+spec.Effect(lvl), uiFace, 0)
				// Sonraki etkinin sağında bedel (elmas + 2 hane) durur.
				if got := 136 + w*textBody + 70; got > perkCardW {
					t.Errorf("%s: %q karta sığmıyor (%.0f)", spec.Name, spec.Effect(lvl), got)
				}
			}
		}
	})
}

// Harita seçim kartında ad, zorluk + rekor ve dalga/altın satırı bilgi
// sütununa sığar.
func TestMapCardInfoFits(t *testing.T) {
	inLanguages(t, func(t *testing.T) {
		column := float64(cardW - cardInfoX - 12)
		for i, m := range maps {
			lines := []string{
				fmt.Sprintf("%d. %s", i+1, m.Name),
				fmt.Sprintf(T("%d dalga, %d altın"), 99, 999),
				fmt.Sprintf(T("Sonsuz rekor: %d"), 999),
			}
			for _, s := range lines {
				if w := textW(s); w > column {
					t.Errorf("%s: %q sütuna sığmıyor (%.0f > %.0f)", m.Name, s, w, column)
				}
			}
			// Zorluk solda, yıldızlar sağa yaslı: çarpışmamalı.
			if w := textW(m.Difficulty()) + 8 + float64(starRowW(10)); w > column {
				t.Errorf("%s: zorluk %q yıldızlara çarpıyor (%.0f)", m.Name, m.Difficulty(), w)
			}
		}
	})
}

// Zindan: hem bölüm hem seed teması; kendi bossu var.
func TestDungeonChapterAndSeedTheme(t *testing.T) {
	m, ok := mapByID("zindan")
	if !ok || !m.Theme.Dungeon {
		t.Fatal("Karanlık Zindan bölümü yok")
	}
	if boss, ok := m.FinalBoss(); !ok || boss != EnemyBossDungeon {
		t.Fatalf("zindanın bossu %v", boss)
	}
	found := false
	for seed := uint64(1); seed <= 200 && !found; seed++ {
		found = seedMap(seed).Theme.Dungeon
	}
	if !found {
		t.Fatal("ilk 200 seed'de zindan çıkmadı")
	}
	l := m.Level()
	kinds := map[DecorKind]bool{}
	for _, d := range l.Decor {
		kinds[d.Kind] = true
	}
	for _, k := range []DecorKind{DecorTree, DecorAutumnTree, DecorRock, DecorTuft} {
		if !kinds[k] {
			t.Errorf("zindanda %d türü süs yok", k)
		}
	}
	for t0 := range trapCycle {
		if f := trapFrame(t0, 5); f < 0 || f > 4 {
			t.Fatalf("tuzak karesi %d aralık dışında", f)
		}
	}
}

// Test modunda her şey sınırsız: can düşmez, gelişim ağacı ve hazine
// odası tamamen açık, elmas harcanmaz ve kayda bir şey yazılmaz.
func TestTestModeIsUnlimited(t *testing.T) {
	g := New(nil)
	saved := 0
	g.UseProgress(save.New(), func(save.Progress) error { saved++; return nil })
	g.SetTestMode(true)
	g.loadMap(0)

	lives := g.lives
	e := NewEnemy(g.level, waveSpecOf(3, EnemyBoss))
	e.Escaped = true
	g.enemies = []*Enemy{e}
	g.removeFinished()
	if g.lives != lives || g.screen != screenPlaying {
		t.Fatalf("test modunda can düştü: %d → %d", lives, g.lives)
	}

	for k := range towerKindCount {
		for lvl := range maxLevel {
			if g.nodeState(k, lvl) != nodeOwned {
				t.Fatalf("test modunda %s %s ağaçta açık değil", k.Spec().Name, roman(lvl+1))
			}
		}
	}
	for k := range perkKindCount {
		if g.perk(k) != k.maxLevel() || g.perkPrice(k) != 0 {
			t.Fatalf("test modunda %s en üst seviyede değil", perkSpecs[k].Name)
		}
		g.buyPerk(k)
	}
	if g.progress.Gems != 0 || len(g.progress.Perks) != 0 || saved != 0 {
		t.Fatalf("test modu kayda dokundu: elmas %d, perk %v, %d yazma", g.progress.Gems, g.progress.Perks, saved)
	}

	// Kapatınca gerçek ilerleme geri gelir.
	g.SetTestMode(false)
	if g.perkLevel(perkTreasure) != 0 || g.ownsTower(TowerSniper) {
		t.Fatal("test modu kapanınca açıklar kalıcı oldu")
	}
}

// Test modundaki kaynak yazısı dalga yazısına kadar sığar.
func TestTestResourcesLabelFits(t *testing.T) {
	inLanguages(t, func(t *testing.T) {
		w, _ := text.Measure(testResourcesLabel+" ", uiFace, 0)
		if w*textBody > waveX {
			t.Fatalf("%q %.0f piksel, dalga yazısı %d'de", testResourcesLabel, w*textBody, waveX)
		}
	})
}

// Nişan alınırken haritaya tıklamak kule menüsünü değil eşyayı atar;
// mağaza yeniden açılınca nişan kapanır.
func TestAimingTakesMapClicks(t *testing.T) {
	g := playing()
	g.money = 1000
	g.buyItem(itemFreeze)
	if g.itemShopOpen || !g.aiming {
		t.Fatal("nişan alırken mağaza kapanmalı")
	}
	g.toggleItemShop()
	if g.aiming {
		t.Fatal("mağaza açılınca nişan kapanmalı")
	}
}
