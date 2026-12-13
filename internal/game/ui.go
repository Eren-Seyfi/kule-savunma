package game

import (
	"bytes"
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/Eren-Seyfi/kule-savunma/internal/assets"
)

// --- Yazı ----------------------------------------------------------------

// Bütün yazılar BoldPixels piksel yazı tipiyle çizilir (Türkçe harfleri
// içerir). Tasarım ızgarası 16 px'tir. Başlıklar 64 px'te (4 kat) tam
// keskindir; gövde yazıları 12 px'in katlarında (24 px = 1,5 kat) çizilir:
// 32 px alt panelin sütunlarına sığmayacak kadar geniş kalıyordu. Her ölçek
// için ayrı bir yüz kullanılır (görüntüyü büyütmek bulanıklaştırırdı).
var fontSource = func() *text.GoTextFaceSource {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(assets.TitleFont))
	if err != nil {
		panic("gömülü yazı tipi bozuk: " + err.Error()) // testler hemen yakalar
	}
	return src
}()

// fontUnit: ölçek 1'deki yazı boyu (piksel); titleSize başlıklarınki.
const (
	fontUnit  = 12
	titleSize = 64
)

// uiFace, ölçek 1'deki yüz. Genişlik ölçmek için kullanılır: yazının
// k ölçekli genişliği, buradaki genişliğin k katıdır.
var uiFace = faceFor(1)

var faces = map[float64]*text.GoTextFace{}

// faceFor, ölçek k'nın yüzü (önbellekli).
func faceFor(k float64) *text.GoTextFace {
	if f, ok := faces[k]; ok {
		return f
	}
	size := fontUnit * k
	if k == textTitle {
		size = titleSize
	}
	f := &text.GoTextFace{Source: fontSource, Size: size}
	faces[k] = f
	return f
}

// Yazı boyutları (fontUnit'in katları). lineH satır aralığıdır; yazı
// tipinin kendi satır yüksekliğinden biraz kısa, ama büyük harfler ve
// alt uzantılar (g, ş) üst üste binmez.
const (
	textBody  = 2 // panel yazıları
	textTitle = 4 // menü başlıkları
	lineH     = 12 * textBody
)

var (
	colText    = color.RGBA{240, 236, 220, 255}
	colDim     = color.RGBA{160, 160, 175, 255}
	colGold    = color.RGBA{255, 210, 90, 255}
	colGood    = color.RGBA{140, 230, 120, 255}
	colWarn    = color.RGBA{255, 140, 110, 255}
	colElite   = color.RGBA{215, 130, 255, 255} // "Çok Zor" haritalar
	colAir     = color.RGBA{140, 200, 255, 255}
	colPanel   = color.RGBA{28, 30, 42, 255}
	colPanelHi = color.RGBA{44, 48, 66, 255}
	colBorder  = color.RGBA{90, 96, 124, 255}
)

// drawText, s'yi (x, y) noktasına çizer. align, x'in yazının neresine
// denk geldiğini söyler (Start = sol kenar, Center = orta).
func drawText(dst *ebiten.Image, s string, x, y float64, scale float64, clr color.Color, align text.Align) {
	op := &text.DrawOptions{}
	op.PrimaryAlign = align
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(clr)
	text.Draw(dst, s, faceFor(scale), op)
}

// --- Düğme ---------------------------------------------------------------

// button, tıklanabilen (ve isteğe bağlı kısayol tuşu olan) bir dikdörtgen.
// Düğmeler her karede buttons() ile yeniden üretilir ("anlık mod" arayüz):
// ayrı bir durum tutmadıkları için ekranla hiç senkron dışı kalmazlar.
type button struct {
	rect    image.Rectangle
	label   string
	sub     string       // ikinci satır (ör. bedel); boş olabilir
	keys    []ebiten.Key // kısayol tuşları
	enabled bool
	active  bool // basılı görünür (ör. seçili kurma modu)
	icon    func(dst *ebiten.Image, r image.Rectangle)
	content func(dst *ebiten.Image, r image.Rectangle) // varsa yazının yerine bu çizilir
	action  func()
}

func (b button) contains(x, y int) bool { return image.Pt(x, y).In(b.rect) }

func (b button) keyPressed() bool {
	for _, k := range b.keys {
		if inpututil.IsKeyJustPressed(k) {
			return true
		}
	}
	return false
}

func (g *Game) drawButton(dst *ebiten.Image, b button) {
	hover := b.enabled && b.contains(g.mouseX, g.mouseY)
	bg, border, fg := colPanelHi, colBorder, color.Color(colText)
	switch {
	case !b.enabled:
		bg, fg = colPanel, colDim
	case b.active:
		bg, border = color.RGBA{60, 92, 60, 255}, colGood
	case hover:
		bg = color.RGBA{64, 70, 96, 255}
	}
	r := b.rect
	x, y, w, h := float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy())
	vector.FillRect(dst, x, y, w, h, bg, false)
	vector.StrokeRect(dst, x+1, y+1, w-2, h-2, 2, border, false)
	if b.content != nil {
		b.content(dst, r)
		return
	}

	tx := float64(r.Min.X + r.Dx()/2)
	align := text.AlignCenter
	if b.icon != nil {
		b.icon(dst, r)
		tx, align = float64(r.Min.X+56), text.AlignStart
	}
	if b.sub == "" {
		drawText(dst, b.label, tx, float64(r.Min.Y+r.Dy()/2-lineH/2), textBody, fg, align)
		return
	}
	top := float64(r.Min.Y + r.Dy()/2 - lineH)
	drawText(dst, b.label, tx, top, textBody, fg, align)
	subClr := color.Color(colGold)
	if !b.enabled {
		subClr = colDim
	}
	drawText(dst, b.sub, tx, top+lineH, textBody, subClr, align)
}

// --- Yerleşim ------------------------------------------------------------

// Alt panel üç sütundan oluşur: kaynaklar + kule düğmeleri, dalga bilgisi,
// seçili kule.
const (
	panelPad = 8
	col1X    = panelPad
	col2X    = 440
	col3X    = 880
	colW     = 400
)

// Menü kutusu: ekranın ortasında.
const (
	menuW    = 440
	menuBtnW = 320
	menuBtnH = 48
	menuGap  = 14
)

// buttons, o anki ekranda görünen bütün düğmeler.
func (g *Game) buttons() []button {
	switch g.screen {
	case screenMenu:
		var items []menuItem
		if r := g.progress.Run; r != nil && !g.testMode {
			items = append(items, menuItem{fmt.Sprintf(T("Devam Et (Dalga %d)"), r.Wave+1), []ebiten.Key{ebiten.KeyD}, func() { g.resumeRun() }})
		}
		items = append(items, menuItem{T("Oyna"), []ebiten.Key{ebiten.KeyEnter, ebiten.KeySpace}, func() { g.screen = screenMapSelect }})
		// Yeni oyuncuya eğitim önerilir. Devam Et varken menü uzamasın
		// diye çıkmaz; eğitim harita seçme ekranında da hep var.
		if len(items) == 1 && !g.progress.Tutorial {
			items = append(items, menuItem{T("Eğitim"), []ebiten.Key{ebiten.KeyE}, g.startTutorial})
		}
		return menuButtons(0, append(items, []menuItem{
			{T("Gelişim Ağacı"), []ebiten.Key{ebiten.KeyG}, func() { g.openShop(screenMenu) }},
			{T("Hazine Odası"), []ebiten.Key{ebiten.KeyO}, func() { g.openPerks(screenMenu) }},
			{T("Başarımlar"), []ebiten.Key{ebiten.KeyB}, func() { g.screen = screenAchievements }},
			{T("Nasıl Oynanır?"), []ebiten.Key{ebiten.KeyH}, func() { g.screen = screenHelp }},
			{T("Ayarlar"), []ebiten.Key{ebiten.KeyA}, func() { g.openSettings(screenMenu) }},
			{g.testModeLabel(), []ebiten.Key{ebiten.KeyT}, func() { g.testMode = !g.testMode }},
			{T("Çıkış"), []ebiten.Key{ebiten.KeyQ}, func() { g.quit = true }},
		}...))
	case screenHelp:
		return menuButtons(len(helpLines), []menuItem{
			{T("Geri"), []ebiten.Key{ebiten.KeyEnter, ebiten.KeyBackspace}, func() { g.screen = screenMenu }},
		})
	case screenPaused:
		return menuButtons(0, []menuItem{
			{T("Devam Et"), []ebiten.Key{ebiten.KeyEnter}, func() { g.screen = screenPlaying }},
			{T("Yeniden Başla"), []ebiten.Key{ebiten.KeyR}, g.restart},
			{T("Ayarlar"), []ebiten.Key{ebiten.KeyA}, func() { g.openSettings(screenPaused) }},
			{T("Kaydet ve Menüye Dön"), []ebiten.Key{ebiten.KeyM}, func() { g.checkpoint(); g.screen = screenMenu }},
			{T("Kaydet ve Çık"), []ebiten.Key{ebiten.KeyQ}, func() { g.checkpoint(); g.quit = true }},
		})
	case screenSettings:
		return g.settingsButtons()
	case screenGameOver:
		return menuButtons(0, []menuItem{
			{T("Yeniden Başla"), []ebiten.Key{ebiten.KeyR, ebiten.KeyEnter}, g.restart},
			{T("Haritalar"), []ebiten.Key{ebiten.KeyH}, func() { g.screen = g.mapsScreen() }},
			{T("Ana Menü"), []ebiten.Key{ebiten.KeyM}, func() { g.screen = screenMenu }},
		})
	case screenVictory:
		items := []menuItem{}
		switch {
		case g.hasNextMap():
			next := g.mapIndex + 1
			items = append(items, menuItem{T("Sonraki Harita"), []ebiten.Key{ebiten.KeyEnter}, func() { g.loadMap(next) }})
		case g.mapIndex == tutorialMapIndex:
			items = append(items, menuItem{T("İlk Harita"), []ebiten.Key{ebiten.KeyEnter}, func() { g.loadMap(0) }})
		case g.mapIndex == seedMapIndex:
			items = append(items, menuItem{T("Sonraki Seed"), []ebiten.Key{ebiten.KeyEnter}, func() {
				g.sys.seedPick = g.def.Seed + 1
				g.loadMap(seedMapIndex)
			}})
		}
		return menuButtons(victoryRows, append(items,
			menuItem{T("Haritalar"), []ebiten.Key{ebiten.KeyH}, func() { g.screen = g.mapsScreen() }},
			menuItem{T("Ana Menü"), []ebiten.Key{ebiten.KeyM}, func() { g.screen = screenMenu }},
		))
	case screenMapSelect:
		return g.mapSelectButtons()
	case screenSeedSelect:
		return g.seedSelectButtons()
	case screenShop:
		return g.shopButtons()
	case screenPerks:
		return g.perkButtons()
	case screenAchievements:
		return g.achievementButtons()
	}
	return g.hudButtons()
}

// testModeLabel, ana menüdeki test modu düğmesinin yazısı.
func (g *Game) testModeLabel() string {
	if g.testMode {
		return T("Test Modu: Açık")
	}
	return T("Test Modu: Kapalı")
}

type menuItem struct {
	label  string
	keys   []ebiten.Key
	action func()
}

// menuButtons, menü kutusunun içine düğmeleri alt alta dizer; lines kadar
// metin satırı başlıkla düğmeler arasına yer bırakır.
func menuButtons(lines int, items []menuItem) []button {
	top := menuTop(len(items), lines) + menuHeaderH + menuTextH(lines)
	x := ScreenWidth/2 - menuBtnW/2
	var bs []button
	for i, it := range items {
		y := top + i*(menuBtnH+menuGap)
		bs = append(bs, button{
			rect:    image.Rect(x, y, x+menuBtnW, y+menuBtnH),
			label:   it.label,
			keys:    it.keys,
			enabled: true,
			action:  it.action,
		})
	}
	return bs
}

// menuHeaderH: menü kutusunda başlık ve alt yazıya ayrılan yükseklik.
const menuHeaderH = 120

// menuLineH: menü kutusundaki metin satırlarının aralığı.
const menuLineH = lineH + 6

func menuTextH(lines int) int { return lines * menuLineH }

// menuHeight ve menuTop, n düğmeli ve lines satırlı menü kutusunun
// boyutunu verir; hem çizim hem tıklama aynı hesabı kullanır.
func menuHeight(n, lines int) int {
	return menuHeaderH + menuTextH(lines) + n*(menuBtnH+menuGap) + panelPad*2
}

// Kutu haritanın ortasına hizalanır; uzun kutu (yardım) ekranın üstünden
// taşmasın diye aşağı kayar.
func menuTop(n, lines int) int { return max(panelPad, hudTop/2-menuHeight(n, lines)/2) }

// waveBtnW, "Dalgayı Başlat" düğmesinin genişliği.
const waveBtnW = 290

// hudButtons, oyun sırasında alt paneldeki düğmeler.
func (g *Game) hudButtons() []button {
	// Kurma menüsü en önde: haritanın üstünde açıldığı için tıklamayı
	// altındaki düğmelerden (test şeridi) önce o almalı.
	bs := g.buildMenuButtons()
	bs = append(bs, g.tutorialButtons()...)
	bs = append(bs, g.itemShopButtons()...)
	bs = append(bs, g.reinforceButton())
	if g.hero != nil {
		bs = append(bs, g.heroButton())
		if g.heroSelected {
			bs = append(bs, g.heroAbilityButton())
		}
	}

	if g.mapIndex == testMapIndex {
		bs = append(bs, g.testBarButtons()...)
	}

	// Dalga başlatma: panelin altında, dalga bilgisinin üç satırının altında.
	// Sağında oyun hızı düğmeleri.
	bs = append(bs, g.speedButtons()...)
	bs = append(bs, g.haltButton())
	bs = append(bs, button{
		rect:    waveButtonRect(),
		label:   g.waveButtonLabel(),
		keys:    []ebiten.Key{ebiten.KeySpace},
		enabled: !g.waveActive,
		action:  g.startWave,
	})

	// Dal kartları en önde: haritanın üstünde açılır, tıklamayı altındaki
	// her şeyden önce almalı.
	bs = append(g.branchButtons(), bs...)

	// Seçili kule: yükselt / onar / sat. Üçü 3. sütuna sığsın diye
	// yazılar kısa tutulur.
	if t := g.selected; t != nil {
		upR, repR, sellR := selectedTowerRects()
		up := button{
			rect:   upR,
			label:  T("Yükselt [U]"),
			sub:    T("son seviye"),
			keys:   []ebiten.Key{ebiten.KeyU},
			action: g.upgradeSelected,
		}
		switch {
		case t.Busy():
			up.label = T("Kuruluyor")
			if t.Upgrading() {
				up.label = T("Yükseliyor")
			}
			if !g.buildingWorks() {
				up.label = T("Bekliyor")
			}
			up.sub = fmt.Sprintf(T("%.1f sn"), float64(t.WorkLeft())/TPS)
		case t.CanUpgrade() && !g.canUseLevel(t.Kind, t.Level+1):
			up.label, up.sub = T("Kilitli"), T("ağaçtan aç")
		case t.CanUpgrade():
			up.sub = fmt.Sprintf(T("%d altın"), t.UpgradeCost())
			up.enabled = g.canAfford(t.UpgradeCost())
			up.active = g.branchPick
		}
		sell := T("Sat [S]")
		if t.Busy() && !t.Upgrading() {
			sell = T("İptal [S]") // kurulum bitmeden: bedelin tamamı geri
		}
		repair := button{
			rect:   repR,
			label:  T("Onar [R]"),
			sub:    T("can tam"),
			keys:   []ebiten.Key{ebiten.KeyR},
			action: g.repairSelected,
		}
		if c := t.RepairCost(); c > 0 {
			repair.sub = fmt.Sprintf(T("%d altın"), c)
			repair.enabled = g.canAfford(c)
		}
		bs = append(bs, up, repair, button{
			rect:    sellR,
			label:   sell,
			sub:     fmt.Sprintf(T("+%d altın"), t.SellValue()),
			keys:    []ebiten.Key{ebiten.KeyS},
			enabled: true,
			action:  g.sellSelected,
		})
		if t.Kind.CanRetarget() {
			bs = append(bs, button{
				rect:    targetButtonRect(t),
				label:   targetButtonLabel(t.Target),
				keys:    []ebiten.Key{ebiten.KeyF},
				enabled: true,
				action:  t.CycleTarget,
			})
		}
	}

	// Menü (duraklat).
	bs = append(bs, button{
		rect:    image.Rect(ScreenWidth-110, hudTop+panelPad, ScreenWidth-panelPad, hudTop+panelPad+30),
		label:   T("Menü"),
		enabled: true,
		action:  func() { g.screen = screenPaused },
	})
	return bs
}

// waveButtonRect, "Dalgayı Başlat" düğmesi.
func waveButtonRect() image.Rectangle {
	const h = 32
	return image.Rect(col2X, ScreenHeight-h-panelPad, col2X+waveBtnW, ScreenHeight-panelPad)
}

// selectedTowerRects: seçili kule panelinin alttaki üç düğmesi.
func selectedTowerRects() (up, repair, sell image.Rectangle) {
	const h = 52
	y := ScreenHeight - h - panelPad
	x := col3X
	next := func(w int) image.Rectangle {
		r := image.Rect(x, y, x+w, y+h)
		x += w + panelPad
		return r
	}
	return next(140), next(116), next(colW - 140 - 116 - 2*panelPad)
}

// Seçili kulenin hedef düğmesi panelde değil, haritada kulenin hemen
// altında durur: alttaki üç düğmenin yanında yer yok, ayrıca oyuncu
// kuleye bakarken düğmeyi de görür.
const (
	targetBtnW = 230
	targetBtnH = 30
)

func targetButtonLabel(m targetMode) string { return T("Hedef: ") + m.String() + T(" [F]") }

// targetButtonRect, düğmeyi kulenin altına koyar; haritanın altındaysa
// üstüne alır, yanlardan da ekrandan taşırmaz.
func targetButtonRect(t *Tower) image.Rectangle {
	x := int(t.Pos.X) - targetBtnW/2
	x = min(max(x, panelPad), ScreenWidth-targetBtnW-panelPad)
	y := int(t.Pos.Y) + TileSize/2 + 4
	if y+targetBtnH > hudTop-4 {
		y = int(t.Pos.Y) - TileSize - targetBtnH // kule görseli yukarı uzandığı için bir karo yukarı
	}
	return image.Rect(x, y, x+targetBtnW, y+targetBtnH)
}

// hotkey, bir tuş ve HUD'da gösterilecek etiketi.
// (ebiten.Key1.String() "Digit1" döndürdüğü için etiketi ayrı tutuyoruz.)
type hotkey struct {
	key   ebiten.Key
	label string
}

// Kurma menüsünde her kule türünü seçen tuş (menü açıkken).
var towerHotkeys = [towerKindCount]hotkey{
	TowerArrow:    {ebiten.Key1, "1"},
	TowerCannon:   {ebiten.Key2, "2"},
	TowerTesla:    {ebiten.Key3, "3"},
	TowerMage:     {ebiten.Key4, "4"},
	TowerMissile:  {ebiten.Key5, "5"},
	TowerShock:    {ebiten.Key6, "6"},
	TowerPoison:   {ebiten.Key7, "7"},
	TowerBallista: {ebiten.Key8, "8"},
	TowerIce:      {ebiten.Key9, "9"},
	TowerSniper:   {ebiten.Key0, "0"},
	TowerTotem:    {ebiten.KeyMinus, "-"},
	TowerBomber:   {ebiten.KeyEqual, "="},
	TowerBarracks: {ebiten.KeyB, "B"},
}

// Kurma menüsü: boş karoya tıklayınca karonun yanında açılan kule
// ızgarası. Hücre: üstte kule simgesi, altta bedel.
const (
	buildMenuCols        = 4
	buildCellW           = 64
	buildCellH           = 76
	buildCellGap         = 4
	buildMenuPad         = 6
	buildMenuTitleH      = 24 // üstte "Kule kur" başlığı
	buildMenuGapFromTile = 6
)

var buildMenuRows = (int(towerKindCount) + buildMenuCols - 1) / buildMenuCols

// buildMenuRect, açık kurma menüsünün kutusu. Karonun sağında açılır,
// sığmazsa solunda; dikeyde karoya ortalanır ve haritanın içinde kalır
// (test haritasında üst şeridin altında).
func (g *Game) buildMenuRect() image.Rectangle {
	w := 2*buildMenuPad + buildMenuCols*buildCellW + (buildMenuCols-1)*buildCellGap
	h := 2*buildMenuPad + buildMenuTitleH + buildMenuRows*buildCellH + (buildMenuRows-1)*buildCellGap
	x := (g.menuTX+1)*TileSize + buildMenuGapFromTile
	if x+w > ScreenWidth {
		x = g.menuTX*TileSize - buildMenuGapFromTile - w
	}
	top := 0
	if g.mapIndex == testMapIndex {
		top = testBarH
	}
	y := g.menuTY*TileSize + TileSize/2 - h/2
	y = min(max(y, top+buildMenuPad), hudTop-buildMenuPad-h)
	return image.Rect(x, y, x+w, y+h)
}

// buildCellRect, kurma menüsünde k türünün hücresi.
func (g *Game) buildCellRect(k TowerKind) image.Rectangle {
	m := g.buildMenuRect()
	col, row := int(k)%buildMenuCols, int(k)/buildMenuCols
	x := m.Min.X + buildMenuPad + col*(buildCellW+buildCellGap)
	y := m.Min.Y + buildMenuPad + buildMenuTitleH + row*(buildCellH+buildCellGap)
	return image.Rect(x, y, x+buildCellW, y+buildCellH)
}

// buildMenuButtons, açık kurma menüsünün kule düğmeleri. Adı ve
// açıklaması üstüne gelince alt panelin 3. sütununda görünür.
func (g *Game) buildMenuButtons() []button {
	if !g.menuOpen || g.screen != screenPlaying {
		return nil
	}
	var bs []button
	for kind := range towerKindCount {
		locked := !g.canUseTower(kind)
		enabled := !locked && g.canAfford(kind.BuildCost())
		bs = append(bs, button{
			rect:    g.buildCellRect(kind),
			label:   kind.Spec().Name,
			keys:    []ebiten.Key{towerHotkeys[kind].key},
			enabled: enabled,
			content: func(dst *ebiten.Image, r image.Rectangle) { g.drawBuildButton(dst, kind, r, enabled, locked) },
			action:  func() { g.buildFromMenu(kind) },
		})
	}
	return bs
}

// hoveredBuildKind, fare kurma menüsünde bir kulenin üstündeyse onun türü.
func (g *Game) hoveredBuildKind() (TowerKind, bool) {
	if !g.menuOpen || g.screen != screenPlaying {
		return 0, false
	}
	for k := range towerKindCount {
		if image.Pt(g.mouseX, g.mouseY).In(g.buildCellRect(k)) {
			return k, true
		}
	}
	return 0, false
}

// overBuildMenu, fare açık kurma menüsünün kutusunun üstünde mi? (Hücre
// arasındaki boşluğa tıklamak haritaya geçmesin.)
func (g *Game) overBuildMenu() bool {
	return g.menuOpen && image.Pt(g.mouseX, g.mouseY).In(g.buildMenuRect())
}

// Test haritasının üst şeridi: her düşman türü için bir gönderme
// düğmesi, yanında gönderilenlerin gücü (dalga no) ve -/+ düğmeleri.
const (
	testBarH = 64
	// Bütün türler + boss + güç ayarı tek satırda ekrana sığsın.
	spawnBtnSize       = (ScreenWidth-7*panelPad-2*testWaveBtnW-testWaveLabelWidth)/spawnSlots - spawnBtnGap
	spawnBtnGap        = 2
	testWaveBtnW       = 40
	testWaveLabelWidth = 168 // "Güç: Dalga 30" sığsın
)

// Şeritte her sıradan tür için bir düğme, en sonda da bölüm sonu
// bossları için tek bir düğme var: her tıklamada sıradaki bossu gönderir
// (altı boss ayrı ayrı ekrana sığmaz).
const (
	spawnSlots    = int(EnemyBossLeaf) + 1
	bossSpawnSlot = spawnSlots - 1
)

// spawnSlotKind, şeritteki slot. düğmenin göndereceği tür.
func (g *Game) spawnSlotKind(slot int) EnemyKind {
	if slot == bossSpawnSlot {
		return g.testBoss
	}
	return EnemyKind(slot)
}

func spawnButtonRect(slot int) image.Rectangle {
	x := panelPad + slot*(spawnBtnSize+spawnBtnGap)
	y := (testBarH - spawnBtnSize) / 2
	return image.Rect(x, y, x+spawnBtnSize, y+spawnBtnSize)
}

// testWaveRects: güç ayarının "-" düğmesi, yazı alanı ve "+" düğmesi.
func testWaveRects() (minus, label, plus image.Rectangle) {
	x := spawnButtonRect(spawnSlots-1).Max.X + 3*panelPad
	y := (testBarH - spawnBtnSize) / 2
	minus = image.Rect(x, y, x+testWaveBtnW, y+spawnBtnSize)
	x = minus.Max.X + panelPad
	label = image.Rect(x, y, x+testWaveLabelWidth, y+spawnBtnSize)
	x = label.Max.X + panelPad
	plus = image.Rect(x, y, x+testWaveBtnW, y+spawnBtnSize)
	return minus, label, plus
}

func (g *Game) testBarButtons() []button {
	var bs []button
	for slot := range spawnSlots {
		k := g.spawnSlotKind(slot)
		bs = append(bs, button{
			rect:    spawnButtonRect(slot),
			label:   k.Spec().Name,
			enabled: true,
			content: func(dst *ebiten.Image, r image.Rectangle) { g.drawEnemyIcon(dst, k, r) },
			action: func() {
				if slot == bossSpawnSlot {
					g.spawnTestEnemies(k, 1) // boss tek gelir; düğme sıradakine geçer
					g.testBoss = nextChapterBoss(k)
					return
				}
				n := 1
				if ebiten.IsKeyPressed(ebiten.KeyShift) {
					n = testSpawnMany
				}
				g.spawnTestEnemies(k, n)
			},
		})
	}
	minus, _, plus := testWaveRects()
	return append(bs,
		button{rect: minus, label: "-", keys: []ebiten.Key{ebiten.KeyBracketLeft},
			enabled: g.testWave > 1, action: func() { g.setTestWave(g.testWave - 1) }},
		button{rect: plus, label: "+", keys: []ebiten.Key{ebiten.KeyBracketRight},
			enabled: g.testWave < g.mapDef().Waves, action: func() { g.setTestWave(g.testWave + 1) }},
	)
}

// hoveredSpawnKind, fare test şeridindeki bir düşman düğmesinin üstündeyse onun türü.
func (g *Game) hoveredSpawnKind() (EnemyKind, bool) {
	if g.screen != screenPlaying || g.mapIndex != testMapIndex {
		return 0, false
	}
	for slot := range spawnSlots {
		if image.Pt(g.mouseX, g.mouseY).In(spawnButtonRect(slot)) {
			return g.spawnSlotKind(slot), true
		}
	}
	return 0, false
}

// Harita seçim ekranı: 2 sütunlu kart ızgarası ve altında "Geri".
const (
	cardW, cardH = 440, 150
	cardGap      = 12 // 4 satır kart + alttaki düğmeler ekrana sığsın
	cardsTop     = 96
	previewTile  = 9                           // önizlemede bir karo kaç piksel
	cardInfoX    = 12 + GridW*previewTile + 12 // kartta bilgi sütununun başı
)

func (g *Game) mapSelectButtons() []button {
	var bs []button
	x0 := ScreenWidth/2 - cardW - cardGap/2
	for i := range maps {
		x := x0 + (i%2)*(cardW+cardGap)
		y := cardsTop + (i/2)*(cardH+cardGap)
		bs = append(bs, button{
			rect:    image.Rect(x, y, x+cardW, y+cardH),
			label:   maps[i].Name,
			keys:    mapHotkeys(i),
			enabled: g.unlocked(i),
			content: func(dst *ebiten.Image, r image.Rectangle) { g.drawMapCard(dst, i, r) },
			action:  func() { g.loadMap(i) },
		})
	}
	// Kartların altında bir sıra düğme: seed haritaları, (test modunda)
	// test haritası ve "Geri".
	items := []menuItem{
		{T("Eğitim [E]"), []ebiten.Key{ebiten.KeyE}, g.startTutorial},
		{T("Seed Haritası [S]"), []ebiten.Key{ebiten.KeyS}, g.openSeedSelect},
		{T("Gelişim Ağacı [G]"), []ebiten.Key{ebiten.KeyG}, func() { g.openShop(screenMapSelect) }},
		{T("Hazine Odası [O]"), []ebiten.Key{ebiten.KeyO}, func() { g.openPerks(screenMapSelect) }},
	}
	if g.testMode {
		items = append(items, menuItem{T("Test Haritası [T]"), []ebiten.Key{ebiten.KeyT}, func() { g.loadMap(testMapIndex) }})
	}
	items = append(items, menuItem{T("Geri"), []ebiten.Key{ebiten.KeyBackspace}, func() { g.screen = screenMenu }})
	rows := (len(maps) + 1) / 2
	bs = append(bs, g.modeSelectButtons()...)
	return append(bs, buttonRow(cardsTop+rows*(cardH+cardGap), items)...)
}

// buttonRow, düğmeleri y yüksekliğinde ekranın ortasına yan yana dizer.
// Çok düğme varsa ekrana sığsınlar diye daralırlar.
func buttonRow(y int, items []menuItem) []button {
	n := len(items)
	bw := min(menuBtnW, (ScreenWidth-2*cardGap-(n-1)*cardGap)/n)
	w := n*bw + (n-1)*cardGap
	x := ScreenWidth/2 - w/2
	var bs []button
	for _, it := range items {
		bs = append(bs, button{
			rect:    image.Rect(x, y, x+bw, y+menuBtnH),
			label:   it.label,
			keys:    it.keys,
			enabled: true,
			action:  it.action,
		})
		x += bw + cardGap
	}
	return bs
}

// mapHotkeys: ilk dokuz harita 1-9 tuşlarıyla seçilebilir.
func mapHotkeys(i int) []ebiten.Key {
	digits := []ebiten.Key{ebiten.Key1, ebiten.Key2, ebiten.Key3, ebiten.Key4,
		ebiten.Key5, ebiten.Key6, ebiten.Key7, ebiten.Key8, ebiten.Key9}
	if i < len(digits) {
		return []ebiten.Key{digits[i]}
	}
	return nil
}
