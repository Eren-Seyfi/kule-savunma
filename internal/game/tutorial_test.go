package game

import (
	"testing"

	"github.com/Eren-Seyfi/kule-savunma/internal/save"
)

// tutorialGame: kaydı olmayan yeni bir oyuncu eğitimi açar.
func tutorialGame(t *testing.T) (*Game, *int) {
	t.Helper()
	g := New(nil)
	saves := 0
	g.UseProgress(save.New(), func(save.Progress) error { saves++; return nil })
	g.startTutorial()
	if g.mapIndex != tutorialMapIndex || g.screen != screenPlaying || g.tutStep != 0 {
		t.Fatal("eğitim açılmadı")
	}
	return g, &saves
}

// tick: bir kare (girdisiz Update gibi): eğitim adımlara bakar, dünya ilerler.
func tick(g *Game, n int) {
	for range n {
		g.updateTutorial()
		if g.screen == screenPlaying {
			g.step()
		}
	}
}

// waitWave, sürmekte olan dalganın bitmesini bekler.
func waitWave(t *testing.T, g *Game) {
	t.Helper()
	for i := 0; g.waveActive; i++ {
		if i > 120*TPS {
			t.Fatal("dalga bitmedi")
		}
		tick(g, 1)
	}
	tick(g, 1)
}

// Eğitim baştan sona, sadece oyuncunun yapabildiği hamlelerle oynanır.
func TestTutorialWalkthrough(t *testing.T) {
	g, _ := tutorialGame(t)
	expect := func(step int) {
		t.Helper()
		if g.tutStep != step {
			t.Fatalf("adım %d, beklenen %d (%q)", g.tutStep, step, tutorialSteps[min(g.tutStep, len(tutorialSteps)-1)].Text)
		}
	}
	tick(g, 2*TPS)
	expect(0) // bilgi adımı kendiliğinden geçmez
	if g.countdown > 0 {
		t.Fatal("eğitimde ilk dalga kendiliğinden gelmemeli")
	}
	g.tutorialButtons()[0].action()
	expect(1)

	tx, ty := tutorialTile[0], tutorialTile[1]
	g.clickTile(tx, ty)
	tick(g, 1)
	expect(2)
	g.buildFromMenu(TowerArrow)
	tick(g, 1)
	expect(3)
	g.startWave()
	tick(g, 1)
	expect(4)
	waitWave(t, g)
	expect(5)
	if g.lives < g.livesAtStart {
		t.Errorf("önerilen yerdeki okçu ilk dalgayı tutamadı: %d/%d can", g.lives, g.livesAtStart)
	}
	if g.countdown > 0 {
		t.Fatal("geri sayım anlatılmadan dalga kendiliğinden gelmemeli")
	}

	g.clickTile(tx, ty)
	tick(g, 1)
	expect(6)
	g.upgradeSelected()
	tick(g, 1)
	expect(7)

	g.selectHero()
	g.orderHero(tileCenter(10, 4)) // dikey kolun ortası
	tick(g, 1)
	expect(8)

	g.clickTile(9, 5)
	g.buildFromMenu(TowerCannon)
	tick(g, 1)
	expect(tutorialAutoStep)
	if g.countdown <= 0 {
		t.Fatal("geri sayım anlatılınca sayım başlamalı")
	}
	g.startWave()
	tick(g, 1)
	expect(10)
	g.tutorialButtons()[0].action()
	if g.tutorialActive() || len(g.tutorialButtons()) != 0 {
		t.Fatal("son adımdan sonra ipucu kalmamalı")
	}
	// Kalan dalgalar geri sayımla kendiliğinden gelir.
	waitWave(t, g)
	if g.countdown <= 0 {
		t.Error("eğitim bitince dalgalar kendiliğinden gelmeli")
	}
}

// Eğitimin kuleleri ağaç kilitliyken de kurulur ve yükselir; diğerleri kilitli kalır.
func TestTutorialUnlocksItsTowers(t *testing.T) {
	g, _ := tutorialGame(t)
	for lvl := range maxLevel {
		if !g.canUseLevel(TowerArrow, lvl) || !g.canUseLevel(TowerCannon, lvl) {
			t.Fatalf("eğitim kulesi %d. seviyede kilitli", lvl+1)
		}
	}
	if g.canUseTower(TowerTesla) {
		t.Error("eğitim ağacın geri kalanını açmamalı")
	}
	g.loadMap(0)
	if g.canUseTower(TowerCannon) {
		t.Error("eğitimin açtığı kule gerçek haritada açık kalmamalı")
	}
}

// Önerilen karo kurulabilir ve okçu oradan yolun iki kolunu da görür.
func TestTutorialTile(t *testing.T) {
	g, _ := tutorialGame(t)
	tx, ty := tutorialTile[0], tutorialTile[1]
	if !g.canBuild(tx, ty) {
		t.Fatal("önerilen karo kurulamıyor")
	}
	r := TowerArrow.Spec().Levels[0].Range
	pos := tileCenter(tx, ty)
	for _, p := range []([2]int){{6, 2}, {10, 4}} {
		if pos.Dist(tileCenter(p[0], p[1])) > r {
			t.Errorf("okçu %v yol karosuna yetişmiyor", p)
		}
	}
}

// Eğitim ilerlemeye sayılmaz: yarım oyun kaydı, elmas ve başarım yok;
// kazanılınca sadece bitti diye işaretlenir.
func TestTutorialProgress(t *testing.T) {
	g, saves := tutorialGame(t)
	g.startWave()
	g.checkpoint()
	if g.progress.Run != nil {
		t.Fatal("eğitim yarım oyun olarak kaydedilmemeli")
	}
	if g.earnsGems() || g.countsProgress() || g.perk(perkTreasure) != 0 {
		t.Fatal("eğitim ilerlemeye sayılmamalı")
	}
	gems := g.progress.Gems
	g.win()
	if !g.progress.Tutorial || *saves == 0 {
		t.Fatal("kazanılan eğitim kaydedilmeli")
	}
	if g.progress.Gems != gems || g.progress.Cleared(tutorialMap.ID) {
		t.Error("eğitim elmas ya da harita zaferi vermemeli")
	}
	bs := g.buttons()
	if bs[0].label != T("İlk Harita") {
		t.Fatalf("zaferde ilk düğme %q", bs[0].label)
	}
	bs[0].action()
	if g.mapIndex != 0 {
		t.Error("İlk Harita düğmesi ilk haritayı açmalı")
	}
}

// Ana menü eğitimi yeni oyuncuya önerir; bitince ya da yarım oyun varken önermez.
func TestMainMenuOffersTutorial(t *testing.T) {
	has := func(g *Game) bool {
		g.screen = screenMenu
		for _, b := range g.buttons() {
			if b.label == T("Eğitim") {
				return true
			}
		}
		return false
	}
	g := New(nil)
	if !has(g) {
		t.Fatal("yeni oyuncuya eğitim önerilmeli")
	}
	g.progress.Run = &save.Run{MapID: maps[0].ID}
	if has(g) {
		t.Error("Devam Et varken menü uzamamalı")
	}
	g.progress.Run = nil
	g.progress.Tutorial = true
	if has(g) {
		t.Error("bitmiş eğitim önerilmemeli")
	}
	g.screen = screenMapSelect
	found := false
	for _, b := range g.buttons() {
		found = found || b.label == T("Eğitim [E]")
	}
	if !found {
		t.Error("harita seçme ekranında eğitim hep olmalı")
	}
}

// İpucu kutusu her dilde sığar ve yolu örtmez.
func TestTutorialBoxFits(t *testing.T) {
	inLanguages(t, func(t *testing.T) {
		g, _ := tutorialGame(t)
		top := hudTop
		for i := range tutorialSteps {
			if n := len(tutorialLines(i)); n > tutLines {
				t.Errorf("adım %d: %d satır (en çok %d)", i+1, n, tutLines)
			}
			top = min(top, tutorialBox(i).Min.Y)
		}
		for tx := range GridW {
			for ty := range GridH {
				if g.level.IsPath(tx, ty) && tileRect(tx, ty).Max.Y > top {
					t.Fatalf("ipucu kutusu yolu örtüyor: %d,%d", tx, ty)
				}
			}
		}
		g.tutStep = 0
		if b := g.tutorialButtons(); len(b) != 1 || textW(b[0].label) > tutBtnW-16 {
			t.Error("Devam düğmesi yok ya da yazısı sığmıyor")
		}
	})
}
