package game

import (
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/Eren-Seyfi/kule-savunma/internal/assets"
	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
	"github.com/Eren-Seyfi/kule-savunma/internal/save"
)

// Ekran görüntüsü modu (-screenshot KLASÖR): oyun kendini sahne sahne
// kurar, her sahneyi her dilde bir PNG'ye çizer ve kapanır. README'nin
// görselleri ve "arayüz bozuldu mu?" diye göz atmak için.
//
// Sahneler oyuncunun yapabildiği şeylerle kurulur (loadMap, startWave,
// step...): görüntüdeki her şey oyunda gerçekten olabilecek bir an.
// Oyuncunun kaydına dokunulmaz: sahneler uydurma bir ilerlemeyle
// (shotProgress) oynanır ve hiçbir şey diske yazılmaz.

// shotScene, bir ekran görüntüsü: dosya adı ve oyunu o ana getiren kurulum.
type shotScene struct {
	name  string
	setup func(g *Game)
}

// shotScenes, çekilen sahneler (sırayla). Yeni bir ekran eklenince buraya
// da bir sahne eklenmeli.
var shotScenes = []shotScene{
	{"menu", func(g *Game) {}},
	{"harita-secimi", func(g *Game) { g.screen = screenMapSelect }},
	{"seed-secimi", func(g *Game) { g.sys.seedPick = 7; g.openSeedSelect() }},
	{"gelisim-agaci", func(g *Game) { g.openShop(screenMenu) }},
	{"hazine-odasi", func(g *Game) { g.openPerks(screenMenu) }},
	{"basarimlar", func(g *Game) { g.screen = screenAchievements }},
	{"nasil-oynanir", func(g *Game) { g.screen = screenHelp }},
	{"ayarlar", func(g *Game) { g.openSettings(screenMenu) }},
	{"ilk-dalga-oncesi", func(g *Game) {
		g.loadMap(0)
		g.shotTowers(TowerArrow, TowerCannon, TowerArrow)
		g.stepFor(TPS) // geri sayım işlesin, dalga önizlemesi görünsün
	}},
	{"egitim", func(g *Game) {
		g.startTutorial()
		g.nextTutorialStep() // hoş geldin yazısı geçildi: parlayan karo görünsün
		g.stepFor(TPS)
	}},
	{"egitim-kahraman", func(g *Game) {
		g.startTutorial()
		g.nextTutorialStep()
		g.clickTile(tutorialTile[0], tutorialTile[1])
		g.buildFromMenu(TowerArrow)
		g.startWave()
		for g.waveActive && g.screen == screenPlaying {
			g.step()
		}
		g.clickTile(tutorialTile[0], tutorialTile[1])
		g.upgradeSelected()
		g.updateTutorial()
		g.stepFor(TPS / 2)
	}},
	{"savas", func(g *Game) { g.shotBattle(1, 5, 7*TPS) }},
	{"kurma-menusu", func(g *Game) {
		g.shotBattle(0, 3, 5*TPS)
		if tiles := g.shotTiles(1); len(tiles) > 0 {
			g.clickTile(tiles[0][0], tiles[0][1])
		}
	}},
	{"dal-secimi", func(g *Game) {
		g.shotBattle(2, 6, 5*TPS)
		if t := g.middleTower(); t != nil {
			t.Level, t.Branch = maxLevel-2, 0
			g.selected, g.branchPick = t, true
		}
	}},
	{"kule-secili", func(g *Game) {
		g.shotBattle(3, 7, 9*TPS)
		g.selected = g.middleTower()
	}},
	{"kahraman", func(g *Game) {
		g.shotBattle(0, 4, 6*TPS)
		g.selectHero()
	}},
	{"esya-dukkani", func(g *Game) {
		g.shotBattle(1, 4, 5*TPS)
		g.toggleItemShop()
	}},
	{"hava-yagmur", func(g *Game) { g.shotWeather(weatherRain) }},
	{"hava-kar", func(g *Game) { g.shotWeather(weatherSnow) }},
	{"hava-sis", func(g *Game) { g.shotWeather(weatherFog) }},
	{"hava-sicak", func(g *Game) { g.shotWeather(weatherHeat) }},
	{"bolum-sonu", func(g *Game) {
		g.shotBattle(5, maps[5].Waves, 9*TPS) // Magma Lordu
	}},
	{"zindan", func(g *Game) { g.shotBattle(6, 8, 8*TPS) }},
	{"duraklatildi", func(g *Game) {
		g.shotBattle(2, 5, 8*TPS)
		g.screen = screenPaused
	}},
	{"zafer", func(g *Game) {
		g.shotBattle(0, 3, 3*TPS)
		g.lives = g.livesAtStart - 2
		g.win()
	}},
	{"oyun-bitti", func(g *Game) {
		g.shotBattle(4, 6, 4*TPS)
		g.lives = 0
		g.step() // can bitince oyun kendisi bitirir
	}},
	{"test-haritasi", func(g *Game) {
		g.testMode = true
		g.loadMap(testMapIndex)
		g.spawnTestEnemies(EnemyBossLeaf, 1)
		g.spawnTestEnemies(EnemyHexer, 3)
		g.stepFor(4 * TPS)
	}},
}

// shotGame, l dilinde, s sahnesine getirilmiş bir oyun. art nil olabilir
// (testler): o zaman sadece durum kurulur.
func shotGame(art *assets.Art, l language, s shotScene) *Game {
	g := New(art)
	p := shotProgress()
	p.Settings.Language = languageSpecs[l].Key
	g.UseProgress(p, nil) // persist yok: hiçbir şey diske yazılmaz
	s.setup(g)
	// Fare ekranın dışında: hiçbir düğme ya da karo vurgulanmasın.
	g.mouseX, g.mouseY = -1000, -1000
	g.hoverTX, g.hoverTY = -1, -1
	return g
}

// shotProgress, ekran görüntüleri için yarı yolda bir oyuncunun kaydı:
// birkaç harita kazanılmış, bazı kuleler ve güçlendirmeler alınmış.
func shotProgress() save.Progress {
	p := save.New()
	for i, stars := range []int{3, 3, 2, 3, 1} {
		p.Record(maps[i].ID, 10)
		p.RecordStars(maps[i].ID, stars)
	}
	p.Gems = 185
	for k := range TowerSniper { // ilk kuleler tam açık, sonrakiler yarım
		levels := maxLevel
		if k >= TowerIce {
			levels = 1
		}
		for lvl := range levels {
			p.Towers = append(p.Towers, levelKey(k, lvl))
		}
	}
	p.Perks = map[string]int{perkSpecs[0].ID: 2, perkSpecs[1].ID: 1}
	for _, a := range achievements[:min(6, len(achievements))] {
		p.Unlock(a.ID)
	}
	p.TotalKills, p.BossKills = 2741, 4
	p.Run = &save.Run{MapID: maps[5].ID, Wave: 6} // menüde "Devam Et" görünsün
	return p
}

// stepFor, dünyayı n tick ilerletir (oyun biterse durur).
func (g *Game) stepFor(n int) {
	for range n {
		if g.screen != screenPlaying {
			return
		}
		g.step()
	}
}

// shotBattle, i. haritada yola dizili kulelerle wave. dalgayı başlatır
// ve ticks kadar oynatır.
func (g *Game) shotBattle(i, wave, ticks int) {
	g.loadMap(i)
	g.shotTowers(TowerArrow, TowerCannon, TowerTesla, TowerMage, TowerBarracks,
		TowerIce, TowerArrow, TowerMissile, TowerPoison, TowerCannon)
	g.money = 650 + 45*wave
	g.wave = wave - 1
	g.countdown = 0 // erken çağırma ödülü mesaja karışmasın
	g.startWave()
	g.stepFor(ticks)
}

// shotWeather, havası w olan bir dalgayı oynatır: o havayı getiren ilk
// haritayı ve dalgayı arar.
func (g *Game) shotWeather(w weatherKind) {
	for i := range maps {
		g.loadMap(i)
		for n := 2; n < maps[i].Waves; n++ {
			if g.weatherFor(n) == w {
				g.shotBattle(i, n, 6*TPS)
				return
			}
		}
	}
	g.shotBattle(0, 2, 6*TPS) // bu hava hiçbir haritada yok: sahne boş kalmasın
}

// shotTowers, kinds kulelerini yol boyunca sırayla, inşaatı bitmiş ve
// seviyeleri karışık olarak kurar.
func (g *Game) shotTowers(kinds ...TowerKind) {
	for i, tile := range g.shotTiles(len(kinds)) {
		k := kinds[i]
		if k.Spec().Attack == attackUnits {
			if _, ok := g.rallyPoint(tile[0], tile[1]); !ok {
				k = TowerArrow
			}
		}
		t := NewTower(k, tile[0], tile[1])
		for lvl := range (i % maxLevel) + 1 {
			t.Level = lvl
			t.Invested += k.Spec().Levels[lvl].Cost
		}
		g.towers = append(g.towers, t)
		g.occupied[tile[0]][tile[1]] = true
		g.builtKinds |= 1 << k
	}
}

// shotTiles, ana yol boyunca aralıklı, yola bitişik ve kurulabilir n
// karo (yer yoksa daha az).
func (g *Game) shotTiles(n int) [][2]int {
	const gap = 2.6 * TileSize // iki kule arası yol mesafesi
	var tiles [][2]int
	wps := g.level.Waypoints
	next := 1.5 * TileSize // girişin hemen önü boş kalsın
	walked := 0.0
	for i := 1; i < len(wps) && len(tiles) < n; i++ {
		a, b := wps[i-1], wps[i]
		seg := a.Dist(b)
		for ; next <= walked+seg && len(tiles) < n; next += gap {
			p := a.Add(b.Sub(a).Scale((next - walked) / seg))
			if t, ok := g.freeTileNear(p); ok {
				tiles = append(tiles, t)
				g.occupied[t[0]][t[1]] = true // aynı karo iki kez seçilmesin
			}
		}
		walked += seg
	}
	for _, t := range tiles {
		g.occupied[t[0]][t[1]] = false
	}
	return tiles
}

// freeTileNear, yoldaki p noktasının yanındaki kurulabilir bir karo.
func (g *Game) freeTileNear(p geom.Vec) ([2]int, bool) {
	tx, ty := floorDiv(int(p.X), TileSize), floorDiv(int(p.Y), TileSize)
	for _, d := range [][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}, {-1, -1}, {1, 1}, {1, -1}, {-1, 1}} {
		if x, y := tx+d[0], ty+d[1]; g.canBuild(x, y) {
			return [2]int{x, y}, true
		}
	}
	return [2]int{}, false
}

// middleTower, haritanın ortasına en yakın, sonraki seviyesi açık
// saldıran kule: seçilince bilgisi ve kartları ekranın kenarına taşmasın,
// yükselt düğmesi de "kilitli" görünmesin.
func (g *Game) middleTower() *Tower {
	mid := geom.Vec{X: ScreenWidth / 2, Y: hudTop / 2}
	var best *Tower
	for _, t := range g.towers {
		if a := t.Kind.Spec().Attack; a == attackNone || a == attackUnits ||
			!g.canUseLevel(t.Kind, min(t.Level+1, maxLevel-1)) {
			continue
		}
		if best == nil || t.Pos.Dist(mid) < best.Pos.Dist(mid) {
			best = t
		}
	}
	return best
}

// Screenshots, ekran görüntüsü modunun ebiten.Game'i: her karede bir
// sahneyi çizip dir/<dil>/<sahne>.png olarak kaydeder, bitince kapanır.
type Screenshots struct {
	art    *assets.Art
	dir    string
	next   int // sıradaki iş: dil * len(shotScenes) + sahne
	canvas *ebiten.Image
}

// NewScreenshots, görüntüleri dir altına yazacak ekran görüntüsü modu.
func NewScreenshots(art *assets.Art, dir string) *Screenshots {
	return &Screenshots{art: art, dir: dir}
}

var _ ebiten.Game = (*Screenshots)(nil)

// Update, sıradaki sahneyi kurar, çizer ve kaydeder. Görüntü Update'te
// çekilir: ReadPixels oyun döngüsü başladıktan sonra çalışır ve burada
// Draw'un karesini beklemeye gerek yok.
func (s *Screenshots) Update() error {
	total := len(shotScenes) * int(languageCount)
	if s.next >= total {
		setLanguage(langTR)
		log.Printf("%d ekran görüntüsü yazıldı: %s", total, s.dir)
		return ebiten.Termination
	}
	l, scene := language(s.next/len(shotScenes)), shotScenes[s.next%len(shotScenes)]
	s.next++
	if s.canvas == nil {
		s.canvas = ebiten.NewImage(ScreenWidth, ScreenHeight)
	}
	g := shotGame(s.art, l, scene)
	s.canvas.Clear()
	g.Draw(s.canvas)
	path := filepath.Join(s.dir, languageSpecs[l].Key, scene.name+".png")
	if err := writePNG(s.canvas, path); err != nil {
		return fmt.Errorf("ekran görüntüsü %s: %w", path, err)
	}
	return nil
}

// Draw, son çekilen sahneyi pencerede de gösterir.
func (s *Screenshots) Draw(screen *ebiten.Image) {
	if s.canvas != nil {
		screen.DrawImage(s.canvas, nil)
	}
}

// Layout, oyunla aynı iç çözünürlük.
func (s *Screenshots) Layout(_, _ int) (int, int) { return ScreenWidth, ScreenHeight }

// writePNG, img'nin piksellerini path'e PNG olarak yazar.
func writePNG(img *ebiten.Image, path string) error {
	b := img.Bounds()
	rgba := image.NewRGBA(b) // ekran opak: önceden çarpılmış alfa düz alfayla aynı
	img.ReadPixels(rgba.Pix)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, rgba); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
