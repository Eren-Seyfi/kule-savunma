package game

import (
	"fmt"
	"math/rand/v2"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Eren-Seyfi/kule-savunma/internal/save"
)

// diskGame: ilerlemesini gerçekten diske yazan (ve okuyan) bir oyun.
func diskGame(t *testing.T) (*Game, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "save.json")
	g := New(nil)
	g.UseProgress(save.New(), func(p save.Progress) error { return save.Save(path, p) })
	return g, path
}

// reopen: oyunu kapatıp açmış gibi kaydı diskten okuyan yeni bir oyun.
func reopen(t *testing.T, path string) *Game {
	t.Helper()
	p, err := save.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	g := New(nil)
	g.UseProgress(p, func(p save.Progress) error { return save.Save(path, p) })
	return g
}

// buildableTiles: haritada kurulabilir ilk n karo.
func buildableTiles(t *testing.T, g *Game, n int) [][2]int {
	t.Helper()
	var tiles [][2]int
	for tx := range GridW {
		for ty := range GridH {
			if g.canBuild(tx, ty) && len(tiles) < n {
				tiles = append(tiles, [2]int{tx, ty})
			}
		}
	}
	if len(tiles) < n {
		t.Fatal("kurulabilir karo yetmiyor")
	}
	return tiles
}

func TestRunSurvivesQuitAndResume(t *testing.T) {
	g, path := diskGame(t)
	g.sys.endless = true
	g.progress.Difficulty = diffNightmare.Spec().Key
	g.loadMap(1)
	tiles := buildableTiles(t, g, 3)

	// Üç kule: III. seviyede dallı, yıpranmış ve hedeflemesi değişmiş bir
	// top; yükseltmesi süren bir okçu; satılmış bir buz kulesi.
	cannon := NewTower(TowerCannon, tiles[0][0], tiles[0][1])
	cannon.Level, cannon.Branch, cannon.Target = 2, 1, targetStrongest
	cannon.life, cannon.Invested, cannon.Dealt, cannon.Kills = 0.6, 420, 1234.5, 17
	arrow := NewTower(TowerArrow, tiles[1][0], tiles[1][1])
	arrow.startWork(90, true)
	arrow.work = 40
	for _, tw := range []*Tower{cannon, arrow} {
		g.towers = append(g.towers, tw)
		g.occupied[tw.TX][tw.TY] = true
	}
	g.retired = append(g.retired, &Tower{Kind: TowerIce, Level: 1, Dealt: 99, Kills: 3})
	g.wave, g.money, g.lives, g.spawned = 4, 333, 7, 41
	g.earlyGold, g.builtKinds, g.itemsBought[itemBomb] = 25, 0b101, 2
	g.hero.dealt = heroLevels[2].XP + 10
	g.hero.levelUp()
	g.loot = append(g.loot, &Loot{Kind: lootChestGold, Gold: 30, Gems: 2})
	rngNext := *g.rngSrc // kayıttan sonra zar aynı sayıyı atmalı

	g.screen = screenPaused
	pressLabel(t, g, "Kaydet ve Menüye Dön")
	if g.screen != screenMenu {
		t.Fatal("kaydedip ana menüye dönmeli")
	}

	g2 := reopen(t, path)
	gems := g2.progress.Gems
	pressLabel(t, g2, "Devam Et (Dalga 5)")
	switch {
	case g2.screen != screenPlaying, g2.mapIndex != 1:
		t.Fatalf("aynı haritada oyun sürmeli: ekran %d, harita %d", g2.screen, g2.mapIndex)
	case g2.wave != 4 || g2.money != 333+30 || g2.lives != 7 || g2.spawned != 41:
		t.Fatalf("dalga/altın/can: %d %d %d %d", g2.wave, g2.money, g2.lives, g2.spawned)
	case g2.progress.Gems != gems+2:
		t.Fatalf("yerde kalan elmas verilmeli: %d", g2.progress.Gems-gems)
	case g2.diff != diffNightmare || !g2.endless:
		t.Fatal("zorluk ve sonsuz mod korunmalı")
	case g2.earlyGold != 25 || g2.builtKinds != 0b101 || g2.itemsBought[itemBomb] != 2:
		t.Fatal("başarım sayaçları ve eşya fiyatları korunmalı")
	case g2.hero.Level != 2 || g2.hero.HP != g2.hero.MaxHP:
		t.Fatalf("kahraman seviyesi %d olmalı", g2.hero.Level)
	case len(g2.towers) != 2 || len(g2.retired) != 1 || g2.retired[0].Kills != 3:
		t.Fatalf("%d kule, %d emekli", len(g2.towers), len(g2.retired))
	}
	c := g2.towerAt(cannon.TX, cannon.TY)
	if c == nil || c.Kind != TowerCannon || c.Level != 2 || c.Branch != 1 || c.Target != targetStrongest ||
		c.life != 0.6 || c.Invested != 420 || c.Dealt != 1234.5 || c.Kills != 17 {
		t.Fatalf("top kulesi bozuldu: %+v", c)
	}
	if a := g2.towerAt(arrow.TX, arrow.TY); a == nil || !a.Busy() || a.work != 40 || !a.upgrading {
		t.Fatal("süren yükseltme kaldığı yerden sürmeli")
	}
	if g2.rng.Uint64() != rand.New(&rngNext).Uint64() {
		t.Error("ganimet zarı kaldığı yerden atmalı")
	}
}

func TestMidWaveQuitResumesFromWaveStart(t *testing.T) {
	g, path := diskGame(t)
	g.loadMap(0)
	g.wave, g.money = 2, 200
	g.startWave()
	g.money = 5 // dalga sırasında harcandı
	g.screen = screenPaused
	pressLabel(t, g, "Kaydet ve Çık")
	if !g.quit {
		t.Fatal("oyun kapanmalı")
	}
	g2 := reopen(t, path)
	if !g2.resumeRun() || g2.wave != 2 || g2.money != 200 || g2.waveActive {
		t.Fatalf("dalga başlamadan önceki hâle dönmeli: dalga %d, altın %d", g2.wave, g2.money)
	}
}

func TestFinishedOrNewGameDropsRun(t *testing.T) {
	g, _ := diskGame(t)
	g.loadMap(0)
	g.checkpoint()
	if g.progress.Run == nil {
		t.Fatal("dalga arasında kayıt alınmalı")
	}
	g.lives = 0
	g.step()
	if g.progress.Run != nil {
		t.Error("oyun bitince kayıt silinmeli")
	}

	g.loadMap(0)
	g.checkpoint()
	winMap(g, 0, 10)
	if g.progress.Run != nil {
		t.Error("zaferde kayıt silinmeli")
	}

	g.loadMap(0)
	g.checkpoint()
	g.loadMap(1) // başka bir haritada yeni oyun
	if g.progress.Run != nil {
		t.Error("yeni oyun eski kaydın yerini almalı")
	}
	g.screen = screenMenu
	for _, b := range g.buttons() {
		if strings.HasPrefix(b.label, "Devam Et") {
			t.Error("kayıt yokken Devam Et görünmemeli")
		}
	}
}

func TestTestGamesAreNeverSaved(t *testing.T) {
	g, _ := diskGame(t)
	g.load(testMapIndex, testMap)
	g.checkpoint()
	if g.progress.Run != nil {
		t.Error("test haritası kaydedilmemeli")
	}
	g.loadMap(0)
	g.SetTestMode(true)
	g.checkpoint()
	if g.progress.Run != nil {
		t.Error("test modunda kayıt alınmamalı")
	}
}

// Ana menüdeki ve ayarlardaki bitmiş oyun "sürüyor" sayılmaz: pencere
// kapanınca kazanılmış bir oyun kayda geri yazılmasın.
func TestFinishedGameIsNotCheckpointedFromMenus(t *testing.T) {
	g, _ := diskGame(t)
	winMap(g, 0, 10)
	for _, s := range []Screen{screenVictory, screenMenu} {
		g.screen = s
		g.checkpoint()
	}
	g.openSettings(screenMenu)
	g.checkpoint()
	if g.progress.Run != nil {
		t.Error("bitmiş oyun kaydedilmemeli")
	}
	g.loadMap(0)
	g.screen = screenPaused
	g.openSettings(screenPaused)
	g.checkpoint()
	if g.progress.Run == nil {
		t.Error("duraklatma menüsünün ayarlarında oyun sürüyor sayılmalı")
	}
}

func TestBrokenRunIsHandled(t *testing.T) {
	g, _ := diskGame(t)
	g.progress.Run = &save.Run{MapID: "silinmis-harita"}
	if g.resumeRun() || g.progress.Run != nil {
		t.Error("haritası olmayan kayıt açılmamalı ve silinmeli")
	}

	g.loadMap(0)
	tx, ty := firstBuildableTile(t, g)
	path := g.level.Routes[0].Waypoints[1]
	g.progress.Run = &save.Run{MapID: maps[0].ID, Lives: 5, Towers: []save.RunTower{
		{Kind: "yok-boyle-kule", X: tx, Y: ty, Life: 1},
		{Kind: TowerArrow.Spec().Key, X: int(path.X) / TileSize, Y: int(path.Y) / TileSize, Life: 1}, // yolun üstü
		{Kind: TowerArrow.Spec().Key, X: 99, Y: 99, Life: 1},
		{Kind: TowerArrow.Spec().Key, X: tx, Y: ty, Level: 9, Branch: 7, Target: 42, Life: 5},
		{Kind: TowerArrow.Spec().Key, X: tx, Y: ty, Life: 1}, // aynı karoya ikinci kule
	}}
	if !g.resumeRun() {
		t.Fatal("bozuk kuleleri olan kayıt yine de açılmalı")
	}
	if len(g.towers) != 1 {
		t.Fatalf("sadece sağlam kule kalmalı, %d kule var", len(g.towers))
	}
	if tw := g.towers[0]; tw.Level != maxLevel-1 || tw.Branch != 1 || tw.Target != 0 || tw.life != 1 {
		t.Errorf("aralık dışı değerler sınırlanmalı: %+v", tw)
	}
}

func TestSeedRunResumes(t *testing.T) {
	g, path := diskGame(t)
	g.sys.seedPick = 42
	g.loadMap(seedMapIndex)
	g.wave = 3
	g.screen = screenPaused
	g.checkpoint()
	g2 := reopen(t, path)
	if !g2.resumeRun() || g2.mapIndex != seedMapIndex || g2.def.Seed != 42 || g2.wave != 3 {
		t.Fatalf("seed haritası sürmeli: harita %d, seed %d, dalga %d", g2.mapIndex, g2.def.Seed, g2.wave)
	}
}

// Devam Et eklenince ana menü yine ekrana sığar.
func TestMainMenuWithResumeFits(t *testing.T) {
	inLanguages(t, func(t *testing.T) {
		g := New(nil)
		g.progress.Run = &save.Run{MapID: maps[0].ID, Wave: 99}
		g.screen = screenMenu
		bs := g.buttons()
		if bs[0].label != fmt.Sprintf(T("Devam Et (Dalga %d)"), 100) {
			t.Fatal("Devam Et menünün başında olmalı")
		}
		top := menuTop(len(bs), 0)
		if top < 0 || top+menuHeight(len(bs), 0) > ScreenHeight {
			t.Errorf("menü ekrandan taşıyor: %d..%d", top, top+menuHeight(len(bs), 0))
		}
		for _, b := range bs {
			if w := textW(b.label); w > menuBtnW-16 {
				t.Errorf("%q düğmeye sığmıyor", b.label)
			}
		}
		g.screen = screenPaused
		for _, b := range g.buttons() {
			if w := textW(b.label); w > menuBtnW-16 {
				t.Errorf("%q düğmeye sığmıyor", b.label)
			}
		}
		// En uzun duraklatma alt yazısı (dalga sürerken) ekrana sığar.
		sub := "Karanlık Zindan - Sonsuz mod, dalga 999  (Kabus)  Kayıt: dalga başından"
		if w := textW(sub) + 4*panelPad; w > ScreenWidth {
			t.Errorf("duraklatma alt yazısı taşıyor (%.0f)", w)
		}
	})
}
