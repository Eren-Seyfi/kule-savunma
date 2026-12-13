// Package game, kule savunma oyununun durumunu ve ebiten.Game
// arayüzünü (Update / Draw / Layout) içerir.
package game

import (
	"fmt"
	"math/rand/v2"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/Eren-Seyfi/kule-savunma/internal/assets"
	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
	"github.com/Eren-Seyfi/kule-savunma/internal/save"
	"github.com/Eren-Seyfi/kule-savunma/internal/sound"
)

// Screen, oyunun hangi ekranda olduğu. Sadece screenPlaying'de zaman akar.
type Screen int

const (
	screenMenu Screen = iota
	screenHelp
	screenMapSelect
	screenPlaying
	screenPaused
	screenGameOver
	screenVictory
	screenSettings
	screenSeedSelect
	screenShop
	screenPerks
	screenAchievements
)

// Game, oyunun tüm durumu. ebiten.Game arayüzünü uygular.
type Game struct {
	screen Screen
	quit   bool // true olunca Update ebiten.Termination döner

	sys *session // ses, sarsıntı, gösterge: haritalar arasında yaşar (bkz. system.go)

	// testMode: denemek için her şey sınırsız: altın azalmaz, can
	// düşmez, gelişim ağacı ve hazine odası baştan sona açık, bütün
	// haritalar açık. Bu modda hiçbir şey kayda işlenmez.
	testMode  bool
	countdown int  // sıradaki dalganın kendiliğinden başlamasına kalan tick (0 = sayım yok)
	countFrom int  // sayımın başladığı değer (erken çağırma ödülünün oranı için)
	halted    bool // oyuncu oyunu durdurdu: dünya ilerlemez

	testWave int       // test haritasında gönderilen düşmanların gücü (dalga no)
	testBoss EnemyKind // test şeridindeki boss düğmesinin göndereceği bölüm sonu bossu

	wonGems  int // son zaferde kazanılan elmas (zafer ekranı için)
	wonStars int // son zaferde alınan yıldız (zafer ekranı için)

	// livesAtStart, bu oyunun başlangıç canı (hazine odasının Surlar'ı
	// dahil). Yıldızlar kalan cana değil, kaybedilen cana bakar.
	livesAtStart int

	// Oyun başlarken seçili zorluk ve mod (oyun boyunca değişmez).
	diff        difficulty
	endless     bool
	endlessBest int // sonsuz oyun bitmeden önceki rekor (oyun bitti ekranı için)

	spawned int // bu haritada çıkan düşman sayısı: rotalar sırayla dağıtılır

	mapIndex int    // maps içinde oynanan harita (ya da testMapIndex, seedMapIndex)
	def      MapDef // oynanan haritanın tanımı

	// Kalıcı ilerleme. saveProgress nil ise (testler) diske yazılmaz.
	progress     save.Progress
	saveProgress func(save.Progress) error

	level       *Level
	towers      []*Tower
	occupied    [GridW][GridH]bool // kule olan kareler (O(1) kontrol)
	enemies     []*Enemy
	projectiles []*Projectile
	rocks       []*rock // kuşatmacıların havadaki taşları
	weatherAge  int     // havanın tick sayacı (parçacıklar ve şimşek için)
	effects     []*Effect
	corpses     []*Corpse
	units       []*Unit // kışla ve elle konuşlandırılan askerler
	loot        []*Loot // yerdeki paralar ve sandıklar

	// rng, ganimetin şansı. Haritanın tohumundan kurulur: aynı oyun aynı
	// ganimeti verir (testler buna güvenir).
	rng    *rand.Rand
	rngSrc *rand.PCG // rng'nin kaynağı: oyun kaydında hâli saklanır

	itemShopOpen bool     // maç içi mağaza penceresi açık
	aiming       bool     // fareyle hedef seçiliyor (bkz. items.go)
	aimItem      itemKind // nişan alınan eşya
	aimReinforce bool     // nişan alınan eşya değil takviye (bkz. deploy.go)

	retired    []*Tower // satılan ya da yıkılan kuleler (istatistik özeti için)
	builtKinds uint32   // bu oyunda kurulan kule türleri (bit maskesi; başarımlar için)
	earlyGold  int      // bu oyunda erken çağırmayla kazanılan altın
	achTick    int      // başarımlara bakma sayacı (bkz. achCheckEvery)
	branchPick bool     // seçili kulenin III. seviye dal kartları açık
	tutStep    int      // eğitim haritasında sıradaki adım (bkz. tutorial.go)

	hero         *Hero              // oyuncunun kahramanı (bkz. hero.go)
	heroSelected bool               // kahraman seçili: haritaya tıklamak onu oraya yollar
	reinforceIn  int                // takviyenin yeniden çağrılmasına kalan süre (tick)
	itemsBought  [itemKindCount]int // bu oyunda alınan eşyalar (bedel artar)
	hornLeft     int                // savaş borusunun kalan süresi (tick)

	money int
	lives int
	wave  int

	waveActive bool
	waveSpec   WaveSpec
	waveTicks  int // dalga başladığından beri geçen tick
	toSpawn    int // bu dalgada çıkacak kalan düşman sayısı
	spawnTimer int

	// Oyuncunun o anki niyeti: ya boş bir karoya kurma menüsü açmıştır
	// (menuOpen, menuTX/TY) ya da bir kule seçmiştir (selected). İkisi
	// aynı anda olmaz.
	menuOpen       bool
	menuTX, menuTY int
	selected       *Tower

	mouseX, mouseY   int
	hoverTX, hoverTY int
	message          string
	messageTimer     int

	art         *assets.Art   // nil olabilir (testler); o zaman Draw bir şey çizmez
	mapImage    *ebiten.Image // statik harita; bir kez çizilip önbelleğe alınır
	shadowImage *ebiten.Image // uçanların gölgesi (bir kez oluşturulur)

	letterbox    *ebiten.Image // pencere kenarlarının çim dokusu (bkz. window.go)
	letterboxKey letterboxKey
	previews     []*ebiten.Image // harita seçim ekranındaki küçük haritalar
}

var _ ebiten.Game = (*Game)(nil) // derleme zamanı arayüz kontrolü

// New, ana menüde bekleyen yeni bir oyun oluşturur. art, çizim için
// gereken görsellerdir; sadece mantığı test eden kod nil verebilir.
func New(art *assets.Art) *Game {
	g := &Game{art: art, progress: save.New(), sys: &session{speedIdx: normalSpeed, seedPick: 1}}
	g.loadMap(0)
	g.screen = screenMenu
	return g
}

// mapAt, i. haritanın tanımı: bir bölüm, test haritası ya da seçim
// ekranında seçili seed'in haritası.
func (g *Game) mapAt(i int) MapDef {
	switch i {
	case testMapIndex:
		return testMap
	case seedMapIndex:
		return seedMap(g.sys.seedPick)
	case tutorialMapIndex:
		return tutorialMap
	}
	return maps[i]
}

// loadMap, i. haritada sıfırdan bir oyun kurar.
func (g *Game) loadMap(i int) { g.load(i, g.mapAt(i)) }

// load, def haritasında sıfırdan bir oyun kurar. Oturum boyunca geçerli
// olanlar (görseller, kazanılan haritalar, test modu) korunur; harita resmi sadece
// harita değiştiyse yeniden çizilir.
func (g *Game) load(i int, def MapDef) {
	lives := startLives
	if def.StartLives > 0 {
		lives = def.StartLives
	}
	src := rand.NewPCG(def.Seed, 0x5eed_100d)
	fresh := Game{
		screen:       screenPlaying,
		sys:          g.sys,
		art:          g.art,
		progress:     g.progress,
		saveProgress: g.saveProgress,
		shadowImage:  g.shadowImage,
		letterbox:    g.letterbox,
		letterboxKey: g.letterboxKey,
		previews:     g.previews,
		testMode:     g.testMode,
		mapIndex:     i,
		def:          def,
		level:        def.Level(),
		money:        def.StartMoney,
		lives:        lives,
		rng:          rand.New(src),
		rngSrc:       src,
	}
	if def.ID == g.def.ID {
		fresh.mapImage = g.mapImage
	} else if g.mapImage != nil {
		g.mapImage.Deallocate() // seed'ler arasında gezinirken resimler birikmesin
	}
	*g = fresh
	g.progress.Run = nil // yeni oyun eski yarım oyunun yerini alır (bkz. runsave.go)
	// Hazine odasının güçlendirmeleri (test haritasında perk() 0 döner).
	g.money += g.perk(perkTreasure) * perkTreasureStep
	g.lives += g.perk(perkWalls) * perkWallsStep
	g.livesAtStart = g.lives
	g.hero = newHero(heroStart(g.level))
	if i != testMapIndex && i != tutorialMapIndex { // test ve eğitim haritası kendi kurallarıyla oynanır
		g.diff, g.endless = g.chosenDifficulty(), g.sys.endless
	} else {
		g.diff = diffNormal
	}
	if g.autoWaves() {
		g.startCountdown(firstWaveDelay)
	}
	if i == testMapIndex {
		g.testWave = 1
		g.testBoss = EnemyBossLeaf
		g.placeTestTowers()
	}
}

// Test haritasında düşman gönderme.
const (
	testSpawnMany   = 5  // Shift ile tıklanınca gönderilen sayı
	testSpawnSpread = 28 // aynı anda gönderilenler arası (piksel)
)

// spawnTestEnemies, yolun başına testWave gücünde n tane k türü düşman
// koyar. Hepsi aynı anda doğar; üst üste binmesinler diye yolun gerisine
// (harita dışına) dizilirler.
func (g *Game) spawnTestEnemies(k EnemyKind, n int) {
	w := waveSpecOf(g.testWave, k)
	w.EnemyHP *= g.mapDef().HPScale
	for i := range n {
		e := NewEnemy(g.level, w)
		back := float64(i * testSpawnSpread)
		e.Pos = e.Pos.Sub(e.Dir.Scale(back))
		e.traveled = -back
		g.enemies = append(g.enemies, e)
	}
}

// setTestWave, gönderilen düşmanların gücünü değiştirir (1..dalga sayısı).
func (g *Game) setTestWave(n int) { g.testWave = min(max(n, 1), g.mapDef().Waves) }

// placeTestTowers, test haritasına her türün her seviyesinden hazır
// (inşaatı bitmiş) birer kule koyar.
func (g *Game) placeTestTowers() {
	for k := range towerKindCount {
		invested := 0
		for lvl := range maxLevel {
			invested += k.Spec().Levels[lvl].Cost
			tx, ty := testTowerTile(k, lvl)
			t := NewTower(k, tx, ty)
			t.Level, t.Invested = lvl, invested
			g.towers = append(g.towers, t)
			g.occupied[tx][ty] = true
		}
	}
}

// UseProgress, diskten okunmuş ilerlemeyi yükler. persist, yeni bir
// zafer olunca ilerlemeyi kaydetmek için çağrılır.
func (g *Game) UseProgress(p save.Progress, persist func(save.Progress) error) {
	if migrateProgress(&p) > 0 && persist != nil {
		persist(p) // dönüştürülmüş kaydı hemen yaz; yazılamazsa bir dahaki açılışta yeniden dönüştürülür
	}
	g.progress, g.saveProgress = p, persist
	g.applyVolumes()  // kayıttaki ses ayarları
	g.applyLanguage() // kayıttaki dil
}

// cleared, i. harita en az bir kez kazanıldı mı?
func (g *Game) cleared(i int) bool { return g.progress.Cleared(maps[i].ID) }

// unlocked, i. harita oynanabilir mi? İlk harita hep açık; diğerleri
// bir öncekini kazanınca açılır.
func (g *Game) unlocked(i int) bool { return g.testMode || i == 0 || g.cleared(i-1) }

// SetTestMode, test modunu açar ya da kapatır (bkz. testMode).
func (g *Game) SetTestMode(on bool) { g.testMode = on }

// canAfford, bedel ödenebilir mi? Test modunda her şey ödenebilir.
func (g *Game) canAfford(cost int) bool { return g.testMode || g.money >= cost }

// spend, bedeli öder. Test modunda altın azalmaz.
func (g *Game) spend(cost int) {
	if !g.testMode {
		g.money -= cost
	}
}

// restart, aynı haritayı baştan başlatır.
func (g *Game) restart() { g.load(g.mapIndex, g.def) }

// mapDef, oynanan haritanın tanımı.
func (g *Game) mapDef() MapDef { return g.def }

// mapsScreen, "Haritalar" düğmesinin götürdüğü ekran: seed haritasından
// gelen oyuncu seed seçimine döner.
func (g *Game) mapsScreen() Screen {
	if g.mapIndex == seedMapIndex {
		return screenSeedSelect
	}
	return screenMapSelect
}

// hasNextMap, kazanılan haritadan sonra oynanacak bir harita var mı?
func (g *Game) hasNextMap() bool { return g.mapIndex >= 0 && g.mapIndex+1 < len(maps) }

// Update, girdiyi işler ve oyun sürüyorsa dünyayı bir tick ilerletir.
func (g *Game) Update() error {
	if ebiten.IsWindowBeingClosed() { // pencere kapatıldı: önce kaydet
		g.checkpoint()
		return ebiten.Termination
	}
	g.readInput()
	g.updateTutorial()
	if g.quit {
		return ebiten.Termination
	}
	g.updateSystem()
	if g.screen == screenPlaying {
		g.runSteps()
	}
	// Mesajlar oyun hızından bağımsız, gerçek zamanda söner.
	if g.messageTimer > 0 {
		g.messageTimer--
	}
	return nil
}

// step, oyun dünyasını bir tick ilerletir.
func (g *Game) step() {
	g.updateCountdown()
	g.updateWave()
	g.applyWeather()

	for _, e := range g.enemies {
		e.Update(g.level)
	}
	for _, e := range g.enemies {
		if e.HealPulse(g.enemies) {
			g.effects = append(g.effects,
				&Effect{Style: effectHeal, Pos: e.Pos, Radius: healRadius, Life: healFxTicks},
				&Effect{Style: effectSprite, Sprite: fxHeal, Pos: e.Pos.Add(geom.Vec{Y: 12})})
		}
	}
	g.enemySkills()
	g.applyTotems()
	building := g.buildingWorks()
	for _, t := range g.towers {
		if t.Busy() && !building {
			continue // inşaat dalgayı bekliyor
		}
		p, fx := t.Update(g.enemies)
		if p != nil {
			g.projectiles = append(g.projectiles, p)
		}
		g.effects = append(g.effects, fx...)
		if t.FireAge == 0 && !t.Busy() { // bu tick ateş etti
			g.play(towerShotSound[t.Kind])
		}
	}
	g.wearTowers()
	g.updateUnits()
	g.updateHero()
	if g.achTick++; g.achTick%achCheckEvery == 0 && g.checkAchievements() {
		g.persist(T("Başarım kaydedilemedi!"))
	}
	g.updateLoot()
	if g.reinforceIn > 0 {
		g.reinforceIn--
	}
	if g.hornLeft > 0 {
		g.hornLeft--
	}
	for _, p := range g.projectiles {
		g.effects = append(g.effects, p.Update(g.enemies)...)
	}
	for _, fx := range g.effects {
		if fx.Age == 0 { // bu tick doğan efekt: sesi ve sarsıntısı
			g.effectFeedback(fx)
		}
		fx.Update()
	}
	for _, c := range g.corpses {
		c.Update()
	}

	g.removeFinished()

	if g.lives <= 0 {
		g.lives = 0
		g.play(sound.GameOver)
		g.shake(0.8)
		g.screen = screenGameOver
		g.menuOpen, g.selected = false, nil
		g.endEndless()
		g.checkAchievements()
		if g.countsProgress() {
			g.progress.Run = nil                    // biten oyun sürdürülemez
			g.persist(T("İlerleme kaydedilemedi!")) // öldürme sayaçları
		}
	}
}

// Layout, iç çözünürlüğü sabit tutar; ebiten oranı bozmadan pencereye
// ölçekler, kenarları da DrawFinalScreen doldurur (bkz. window.go).
func (g *Game) Layout(_, _ int) (int, int) {
	return ScreenWidth, ScreenHeight
}

// --- Oyuncu eylemleri -------------------------------------------------
// Girdi (input.go) ve düğmeler (ui.go) sadece bu fonksiyonları çağırır;
// testler de aynılarını çağırarak oyunu fare/klavye olmadan sınar.

// clickTile, haritada sol tık: boş karoya kurma menüsünü açar (açıksa
// oraya taşır), kuleye tıklanırsa onu seçer, başka yerde ikisini de kapatır.
func (g *Game) clickTile(tx, ty int) {
	g.menuOpen, g.selected, g.itemShopOpen, g.heroSelected = false, nil, false, false
	g.branchPick = false
	if g.canBuild(tx, ty) {
		g.menuOpen, g.menuTX, g.menuTY = true, tx, ty
		return
	}
	g.selected = g.towerAt(tx, ty)
}

// buildFromMenu, kurma menüsünde seçilen kuleyi menünün karosuna kurar;
// kurulursa menü kapanır.
func (g *Game) buildFromMenu(kind TowerKind) {
	if g.menuOpen && g.tryBuild(kind, g.menuTX, g.menuTY) {
		g.menuOpen = false
	}
}

// cancel, sağ tık / Esc: önce kurma menüsünü, sonra seçimi kapatır.
// Kapatacak bir şey yoksa false döner (Esc o zaman menüyü açar).
func (g *Game) cancel() bool {
	switch {
	case g.aiming:
		g.cancelAim()
	case g.menuOpen:
		g.menuOpen = false
	case g.branchPick:
		g.branchPick = false
	case g.selected != nil:
		g.selected = nil
	case g.heroSelected:
		g.heroSelected = false
	default:
		return false
	}
	return true
}

func (g *Game) canBuild(tx, ty int) bool {
	return inBounds(tx, ty) && !g.level.IsPath(tx, ty) &&
		!g.level.IsBlocked(tx, ty) && !g.occupied[tx][ty]
}

// tryBuild, (tx, ty) karosuna kind türünde kule kurmaya başlar; karo
// uygun değilse ya da altın yetmezse false döner.
func (g *Game) tryBuild(kind TowerKind, tx, ty int) bool {
	if !g.canBuild(tx, ty) {
		return false
	}
	if !g.canUseTower(kind) {
		g.showMessage(T("Bu kule kilitli: gelişim ağacından aç"))
		return false
	}
	if kind.Spec().Attack == attackUnits {
		if _, ok := g.rallyPoint(tx, ty); !ok {
			g.showMessage(T("Kışla yola en çok 2 karo uzakta kurulabilir"))
			return false
		}
	}
	cost := kind.BuildCost()
	if !g.canAfford(cost) {
		g.showMessage(T("Yetersiz altın!"))
		return false
	}
	g.spend(cost)
	g.builtKinds |= 1 << kind
	t := NewTower(kind, tx, ty)
	t.StartConstruction()
	g.towers = append(g.towers, t)
	g.occupied[tx][ty] = true
	g.play(sound.Build)
	return true
}

// applyTotems, her kulenin totem gücünü yeniden hesaplar: menzilinde
// olduğu totemlerden en güçlüsü geçer (güçler toplanmaz, yoksa totem
// yığmak her şeyi ezerdi). Totemler birbirini güçlendirmez.
func (g *Game) applyTotems() {
	horn := 0.0
	if g.hornLeft > 0 {
		horn = hornBuff // savaş borusu totemin üstüne eklenir
	}
	for _, t := range g.towers {
		t.buff = 0
		if t.Kind.Spec().Attack != attackNone {
			t.buff = horn
		}
	}
	for _, totem := range g.towers {
		s := totem.Stats()
		if s.Buff == 0 || !totem.Active() {
			continue
		}
		for _, t := range g.towers {
			if t.Kind.Spec().Attack != attackNone && t.Pos.Dist(totem.Pos) <= s.Range {
				t.buff = max(t.buff, s.Buff+horn)
			}
		}
		if s.Slow > 0 { // Sis Totemi: yakındaki düşmanlar yavaşlar
			for _, e := range g.enemies {
				if e.Active() && e.Pos.Dist(totem.Pos) <= s.Range {
					e.Slow(s.Slow, totemAuraTicks)
				}
			}
		}
	}
}

// totemAuraTicks: Sis Totemi'nin yavaşlatması alandan çıkınca bu kadar sürer.
const totemAuraTicks = TPS / 2

func (g *Game) towerAt(tx, ty int) *Tower {
	for _, t := range g.towers {
		if t.TX == tx && t.TY == ty {
			return t
		}
	}
	return nil
}

// upgradeSelected, seçili kuleyi parası yetiyorsa bir seviye yükseltir.
func (g *Game) upgradeSelected() {
	t := g.selected
	if t == nil || !t.CanUpgrade() {
		return
	}
	if !g.canUseLevel(t.Kind, t.Level+1) {
		g.showMessage(T("Bu seviye kilitli: gelişim ağacından aç"))
		return
	}
	if !g.canAfford(t.UpgradeCost()) {
		g.showMessage(T("Yetersiz altın!"))
		return
	}
	if t.needsBranch() { // III. seviye: önce dal seçilir (bkz. branchButtons)
		g.branchPick = !g.branchPick
		return
	}
	g.spend(t.UpgradeCost())
	t.Upgrade()
	g.play(sound.Build)
}

// upgradeSelectedBranch, dal seçim kartından: seçili kuleyi b. dalla
// III. seviyeye yükseltir.
func (g *Game) upgradeSelectedBranch(b int) {
	t := g.selected
	g.branchPick = false
	if t == nil || !t.needsBranch() || !g.canUseLevel(t.Kind, t.Level+1) {
		return
	}
	if !g.canAfford(t.UpgradeCost()) {
		g.showMessage(T("Yetersiz altın!"))
		return
	}
	g.spend(t.UpgradeCost())
	t.UpgradeBranch(b)
	g.play(sound.Build)
}

// sellSelected, seçili kuleyi kaldırır ve bedelinin bir kısmını geri verir.
func (g *Game) sellSelected() {
	t := g.selected
	if t == nil {
		return
	}
	g.money += t.SellValue()
	g.removeTower(t)
}

// repairSelected, seçili kulenin canını parası yetiyorsa doldurur.
func (g *Game) repairSelected() {
	t := g.selected
	if t == nil || t.RepairCost() == 0 {
		return
	}
	if !g.canAfford(t.RepairCost()) {
		g.showMessage(T("Yetersiz altın!"))
		return
	}
	g.spend(t.RepairCost())
	t.Repair()
	g.play(sound.Build)
}

// wearTowers, dalga sürerken kuleleri yıpratır; canı biten kule yıkılır.
// Test haritasının hazır kuleleri yıpranmaz.
func (g *Game) wearTowers() {
	if !g.waveActive || g.mapIndex == testMapIndex {
		return
	}
	rate := or1(g.weather().Spec().Wear)
	for _, t := range slices.Clone(g.towers) {
		if t.wear(rate) {
			g.removeTower(t)
			g.showMessage(t.Kind.Spec().Name + T(" yıkıldı!"))
			g.shake(0.15)
		}
	}
}

// removeTower, kuleyi yıkılış efektiyle haritadan kaldırır.
func (g *Game) removeTower(t *Tower) {
	g.retired = append(g.retired, t) // oyun sonu özetinde yer alsın
	g.effects = append(g.effects, &Effect{Style: effectCollapse, Pos: t.Pos, Kind: t.Kind, Level: t.Level, Life: collapseTicks})
	g.occupied[t.TX][t.TY] = false
	g.towers = slices.DeleteFunc(g.towers, func(o *Tower) bool { return o == t })
	if g.selected == t {
		g.selected = nil
	}
}

func (g *Game) startWave() {
	if g.waveActive || g.screen != screenPlaying || !g.wavesLeft() {
		return
	}
	g.checkpoint()          // dalga ortasında çıkılırsa buradan sürer
	early := g.earlyBonus() // sayım bitmeden çağrıldıysa; kendiliğinden başlarken 0
	g.money += early
	g.earlyGold += early
	g.wave++
	g.countdown = 0
	g.waveSpec = g.waveFor(g.wave)
	g.toSpawn = g.waveSpec.Count
	g.spawnTimer = 0
	g.waveTicks = 0
	g.waveActive = true
	spec := g.waveSpec.Kind.Spec()
	var msg string
	if spec.Chapter {
		g.play(sound.BossRoar)
		g.shake(0.5)
		msg = fmt.Sprintf(T("Bölüm sonu: %s geliyor!"), spec.Name)
	} else {
		g.play(sound.WaveStart)
		msg = fmt.Sprintf(T("Dalga %d: %d × %s"), g.wave, g.waveSpec.Count, spec.Name)
		if spec.Flying {
			msg += T(" (uçan!)")
		}
	}
	if w := g.weather(); w != weatherClear {
		msg += T("  Hava: ") + w.Spec().Name
	}
	if early > 0 {
		msg += fmt.Sprintf(T("  Erken: +%d altın"), early)
		g.play(sound.Coins)
	}
	g.showMessage(msg)
}

// --- Dünya -------------------------------------------------------------

func (g *Game) updateWave() {
	if !g.waveActive {
		return
	}
	g.waveTicks++
	if g.toSpawn > 0 {
		g.spawnTimer--
		if g.spawnTimer <= 0 {
			e := NewEnemyOn(g.level, g.spawned%len(g.level.Routes), g.waveSpec)
			g.enemies = append(g.enemies, e)
			if e.Kind.Spec().Chapter { // bölüm sonu bossu girişte kükrer
				g.effects = append(g.effects, &Effect{Style: effectSprite, Sprite: fxRoar, Pos: e.Pos, Scale: 1.5})
			}
			g.spawned++
			g.toSpawn--
			g.spawnTimer = spawnInterval
		}
		return
	}
	if len(g.enemies) == 0 {
		g.waveActive = false
		g.money += g.waveSpec.ClearBonus
		msg := fmt.Sprintf(T("Dalga bitti! +%d altın"), g.waveSpec.ClearBonus)
		g.showMessage(msg)
		if !g.wavesLeft() {
			g.collectAllLoot() // yerde kalan ganimet kaybolmasın
			g.win()
		} else {
			g.play(sound.WaveClear)
			g.checkpoint() // öldürme sayaçları ve dalga arası kaydı
			if g.autoWaves() {
				g.startCountdown(waveDelay)
			}
		}
	}
}

// win, haritayı kazandırır: ilerlemeyi işler, gerekirse diske yazar ve
// zafer ekranını açar.
func (g *Game) win() {
	g.screen = screenVictory
	g.menuOpen, g.selected = false, nil
	g.play(sound.Victory)
	g.wonStars = min(starsFor(g.livesAtStart-g.lives, g.livesAtStart), g.diff.Spec().MaxStars)

	if g.mapIndex == tutorialMapIndex {
		g.finishTutorial()
		return
	}
	if g.testMode || g.mapIndex == testMapIndex {
		return // test oyunu ilerlemeye sayılmaz
	}
	g.progress.Run = nil // biten oyun sürdürülemez
	g.progress.RecordStars(g.def.ID, g.wonStars)
	firstWin := !g.progress.Cleared(g.def.ID)
	g.wonGems = g.diff.scaleGems(victoryGems(g.def, g.lives, firstWin))
	g.progress.Gems += g.wonGems
	g.progress.Record(g.def.ID, g.lives)
	g.checkAchievements()
	// Elmas her zaferde değiştiği için kayıt her zaferde yazılır.
	if g.saveProgress != nil {
		if err := g.saveProgress(g.progress); err != nil {
			g.showMessage(T("İlerleme kaydedilemedi!"))
			return
		}
	}
	if firstWin && g.hasNextMap() {
		g.showMessage(T("Yeni harita açıldı: ") + maps[g.mapIndex+1].Name)
	}
}

// waveFor, bu haritada n. dalganın değerleri: ortak zorluk eğrisi
// (waveSpec) haritanın can çarpanıyla ölçeklenir.
// Haritanın son dalgası, bölüm sonu bossu varsa onun dalgasıdır.
//
// Sonsuz modda bölüm sonu bossu her m.Waves dalgada bir döner ve son
// dalgadan sonra canlar üstel artar (bkz. endlessScale). Zorluk düşmanın
// canını ve hızını çarpar.
func (g *Game) waveFor(n int) WaveSpec {
	m := g.mapDef()
	w := waveSpec(n)
	if boss, ok := m.FinalBoss(); ok && (n == m.Waves || g.endless && n%m.Waves == 0) {
		w = bossWaveSpec(n, boss)
	}
	d := g.diff.Spec()
	w.EnemyHP *= m.HPScale * d.HP
	w.EnemySpeed *= d.Speed
	if g.endless {
		w.EnemyHP *= endlessScale(n, m.Waves)
	}
	return w
}

// removeFinished, ölen/kaçan düşmanların sonucunu uygular ve işi
// biten nesneleri listelerden çıkarır.
func (g *Game) removeFinished() {
	var spawned []*Enemy
	for _, e := range g.enemies {
		switch {
		case e.Dead:
			g.recordKill(e)
			switch spec := e.Kind.Spec(); {
			case spec.Chapter:
				g.play(sound.BossDie)
				g.shake(1)
				g.effects = append(g.effects, &Effect{Style: effectSprite, Sprite: fxBoom, Pos: e.HitPos().Add(geom.Vec{Y: 30}), Scale: 1.5})
			case spec.Boss:
				g.play(sound.BossDie)
				g.shake(0.6)
			default:
				g.play(sound.EnemyDie)
			}
			g.money += e.Reward
			g.corpses = append(g.corpses, newCorpse(e))
			spawned = append(spawned, e.Split()...)
			if fx := deathFx(e); fx != nil {
				g.effects = append(g.effects, fx)
			}
			g.dropLoot(e)
		case e.Escaped:
			if !g.testMode { // test modunda can sınırsız
				g.lives -= e.Kind.LivesCost()
			}
			g.play(sound.LifeLost)
			g.shake(0.25 * float64(e.Kind.LivesCost()))
		}
	}
	// slices.DeleteFunc yerinde siler ve kalan kuyruğu sıfırlar,
	// böylece silinen işaretçiler çöp toplayıcıya bırakılır.
	g.enemies = slices.DeleteFunc(g.enemies, func(e *Enemy) bool { return !e.Active() })
	g.enemies = append(g.enemies, spawned...) // parçalar silmeden sonra eklenir
	g.projectiles = slices.DeleteFunc(g.projectiles, func(p *Projectile) bool { return p.Done })
	g.effects = slices.DeleteFunc(g.effects, (*Effect).Done)
	g.corpses = slices.DeleteFunc(g.corpses, (*Corpse).Done)
	g.loot = slices.DeleteFunc(g.loot, func(l *Loot) bool { return l.done })
}

// enemiesLeft, bu dalgada henüz ölmemiş/kaçmamış düşman sayısı
// (çıkmayı bekleyenler dahil).
func (g *Game) enemiesLeft() int { return len(g.enemies) + g.toSpawn }

func (g *Game) showMessage(s string) {
	g.message = s
	g.messageTimer = messageDuration
}
