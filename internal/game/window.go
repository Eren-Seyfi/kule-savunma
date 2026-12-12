package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"
)

// Ekran uyumu: oyun her zaman ScreenWidth×ScreenHeight iç çözünürlükte
// çizilir (Layout), ebiten de bunu oranı bozmadan pencereye sığdırır.
// Pencerenin oranı farklıysa kalan kenarlar siyah kalmasın diye oynanan
// haritanın karartılmış çimiyle doldurulur (DrawFinalScreen).

// Pencere, açılışta monitörün en çok bu kadarını kaplar; kalan pay
// başlık çubuğu, görev çubuğu ve paneller için.
const (
	windowFillW = 0.9
	windowFillH = 0.85

	minWindowScale = 0.5 // pencere bundan küçülemez (yazılar okunmaz olur)
	letterboxDim   = 0.4 // kenarlardaki çimin parlaklığı
)

// WindowSize, monitorW×monitorH bir ekrana sığan en büyük pencere boyutu.
// Oyunun oranı korunur. Monitör bilinmiyorsa (0) iç çözünürlük döner.
func WindowSize(monitorW, monitorH int) (int, int) {
	if monitorW <= 0 || monitorH <= 0 {
		return ScreenWidth, ScreenHeight
	}
	s := min(windowFillW*float64(monitorW)/ScreenWidth, windowFillH*float64(monitorH)/ScreenHeight)
	return int(ScreenWidth * s), int(ScreenHeight * s)
}

// MinWindowSize, pencerenin küçültülebileceği en küçük boyut.
func MinWindowSize() (int, int) {
	return int(ScreenWidth * minWindowScale), int(ScreenHeight * minWindowScale)
}

// toggleFullscreen, tam ekranı açar ya da kapatır (F11).
func toggleFullscreen() { ebiten.SetFullscreen(!ebiten.IsFullscreen()) }

// DrawFinalScreen, ebiten.FinalScreenDrawer: oyunun çizildiği iç ekranı
// pencereye koyar. Önce kenarları çimle doldurur, sonra iç ekranı ebiten'in
// varsayılan yöntemiyle (piksel sanatı için doğru süzgeçle) üstüne çizer.
func (g *Game) DrawFinalScreen(screen ebiten.FinalScreen, offscreen *ebiten.Image, geoM ebiten.GeoM) {
	g.drawLetterbox(screen, geoM)
	ebiten.DefaultDrawFinalScreen(screen, offscreen, geoM)
}

// letterboxKey, kenar dokusunun önbellek anahtarı: tema ya da gereken
// karo sayısı değişince doku yeniden çizilir.
type letterboxKey struct {
	theme      Theme
	cols, rows int
}

// drawLetterbox, iç ekranın dışında kalan kenarları oynanan haritanın
// çimiyle doldurur. Doku, oyunun karo ızgarasıyla hizalanır; böylece çim
// oyun alanının kenarında kesintisiz devam eder.
func (g *Game) drawLetterbox(screen ebiten.FinalScreen, geoM ebiten.GeoM) {
	ox, oy := geoM.Element(0, 2), geoM.Element(1, 2) // iç ekranın sol üst köşesi
	if g.art == nil || (ox < 1 && oy < 1) {
		return // kenar yok: iç ekran pencereyi tam dolduruyor
	}
	scale := geoM.Element(0, 0)
	tile := TileSize * scale
	// Izgarayı iç ekranın köşesinden sola/yukarı doğru pencerenin kenarına uzat.
	padX, padY := math.Ceil(ox/tile), math.Ceil(oy/tile)
	sb := screen.Bounds()
	cols := int(math.Ceil(float64(sb.Dx())/tile)) + 2
	rows := int(math.Ceil(float64(sb.Dy())/tile)) + 2

	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterPixelated}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(ox-padX*tile, oy-padY*tile)
	op.ColorScale.Scale(letterboxDim, letterboxDim, letterboxDim, 1)
	screen.DrawImage(g.letterboxImage(cols, rows), op)
}

// letterboxImage, cols×rows karoluk, temaya göre boyanmış çim dokusu
// (önbellekli: sadece tema ya da pencere boyu değişince yeniden çizilir).
func (g *Game) letterboxImage(cols, rows int) *ebiten.Image {
	key := letterboxKey{theme: g.mapDef().Theme, cols: cols, rows: rows}
	if g.letterbox != nil && g.letterboxKey == key {
		return g.letterbox
	}
	if g.letterbox != nil {
		g.letterbox.Deallocate()
	}
	g.letterbox = ebiten.NewImage(cols*TileSize, rows*TileSize)
	g.drawGround(g.letterbox, key.theme)
	g.letterboxKey = key
	return g.letterbox
}

// drawGround, dst'yi temanın rengiyle boyanmış çim dokusuyla doldurur.
func (g *Game) drawGround(dst *ebiten.Image, th Theme) {
	if th.Dungeon {
		fillTiled(dst, g.art.DungeonGround)
		return
	}
	ground := ebiten.NewImage(dst.Bounds().Dx(), dst.Bounds().Dy())
	defer ground.Deallocate()
	fillTiled(ground, g.art.Tiles.Frame(tileGrass[1], tileGrass[0]))

	var cm colorm.ColorM
	if th.Saturation > 0 {
		cm.ChangeHSV(0, th.Saturation, 1)
	}
	op := &colorm.DrawImageOptions{}
	op.ColorScale.Scale(th.Ground[0], th.Ground[1], th.Ground[2], 1)
	colorm.DrawImage(dst, ground, cm, op)
}
