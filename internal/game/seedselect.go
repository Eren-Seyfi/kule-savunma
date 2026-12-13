package game

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Seed seçim ekranı: solda büyük önizleme ve altında seed seçici, sağda
// haritanın bilgileri ve Oyna/Geri düğmeleri.
const (
	seedPreviewTile = 32 // önizlemede bir karo kaç piksel (yarım boy)
	seedPreviewW    = GridW * seedPreviewTile
	seedPreviewH    = GridH * seedPreviewTile
	seedColGap      = 32
	seedLeft        = (ScreenWidth - seedPreviewW - seedColGap - menuBtnW) / 2
	seedTop         = 110
	seedInfoX       = seedLeft + seedPreviewW + seedColGap
	seedArrowW      = 48
	seedLabelW      = 240
)

// seedPickerRects: önceki düğmesi, seed yazısının alanı, sonraki düğmesi.
func seedPickerRects() (prev, label, next image.Rectangle) {
	y := seedTop + seedPreviewH + 20
	cx := seedLeft + seedPreviewW/2
	label = image.Rect(cx-seedLabelW/2, y, cx+seedLabelW/2, y+menuBtnH)
	prev = image.Rect(label.Min.X-seedArrowW, y, label.Min.X, y+menuBtnH)
	next = image.Rect(label.Max.X, y, label.Max.X+seedArrowW, y+menuBtnH)
	return prev, label, next
}

// openSeedSelect, seed seçim ekranını açar.
func (g *Game) openSeedSelect() { g.screen = screenSeedSelect }

// changeSeed, seçili tohumu delta kadar kaydırır; 1'in altına inmez.
func (g *Game) changeSeed(delta int) {
	s := int64(g.sys.seedPick) + int64(delta)
	g.sys.seedPick = uint64(max(s, 1))
}

func (g *Game) seedSelectButtons() []button {
	prev, _, next := seedPickerRects()
	y := seedTop + seedPreviewH - menuBtnH
	return []button{
		{rect: prev, label: "<", keys: []ebiten.Key{ebiten.KeyArrowLeft},
			enabled: g.sys.seedPick > 1, action: func() { g.changeSeed(-1) }},
		{rect: next, label: ">", keys: []ebiten.Key{ebiten.KeyArrowRight},
			enabled: true, action: func() { g.changeSeed(+1) }},
		{rect: image.Rect(seedInfoX, y-menuBtnH-menuGap, seedInfoX+menuBtnW, y-menuGap),
			label: T("Oyna [Enter]"), keys: []ebiten.Key{ebiten.KeyEnter},
			enabled: true, action: func() { g.loadMap(seedMapIndex) }},
		{rect: image.Rect(seedInfoX, y, seedInfoX+menuBtnW, y+menuBtnH),
			label: T("Geri"), keys: []ebiten.Key{ebiten.KeyBackspace},
			enabled: true, action: func() { g.screen = screenMapSelect }},
	}
}

// seedPreview, seçili tohumun haritasının küçültülmüş resmi. Tohum
// değişince eskisi bırakılıp yenisi çizilir.
func (g *Game) seedPreview() *ebiten.Image {
	s := g.sys
	if s.seedPreview != nil && s.seedPreviewOf == s.seedPick {
		return s.seedPreview
	}
	if s.seedPreview != nil {
		s.seedPreview.Deallocate()
	}
	m := seedMap(s.seedPick)
	full := g.renderMap(m.Level(), m.Theme)
	defer full.Deallocate()
	img := ebiten.NewImage(seedPreviewW, seedPreviewH)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(seedPreviewTile/float64(TileSize), seedPreviewTile/float64(TileSize))
	img.DrawImage(full, op)
	s.seedPreview, s.seedPreviewOf = img, s.seedPick
	return img
}

// drawSeedSelect, seed ekranının düğme dışındaki her şeyi.
func (g *Game) drawSeedSelect(dst *ebiten.Image) {
	vector.FillRect(dst, 0, 0, ScreenWidth, ScreenHeight, colOverlay, false)
	drawText(dst, T("Seed Haritası"), ScreenWidth/2, 40, textTitle, colGold, text.AlignCenter)
	drawText(dst, g.modeSummary(), 24, 52, textBody, colDim, text.AlignStart)

	// Bütün içeriğin arkasında bir panel: arkadaki harita yazıları bozmasın.
	_, label, _ := seedPickerRects()
	const pad = 16
	px, py := float32(seedLeft-pad), float32(seedTop-pad)
	pw := float32(seedPreviewW + seedColGap + menuBtnW + 2*pad)
	ph := float32(label.Max.Y+12+2*lineH+pad) - py
	vector.FillRect(dst, px, py, pw, ph, colPanel, false)
	vector.StrokeRect(dst, px+1, py+1, pw-2, ph-2, 2, colBorder, false)

	m := seedMap(g.sys.seedPick)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(seedLeft, seedTop)
	dst.DrawImage(g.seedPreview(), op)
	vector.StrokeRect(dst, seedLeft-1, seedTop-1, seedPreviewW+2, seedPreviewH+2, 2, colBorder, false)

	vector.StrokeRect(dst, float32(label.Min.X)+1, float32(label.Min.Y)+1, float32(label.Dx())-2, float32(label.Dy())-2, 2, colBorder, false)
	drawText(dst, fmt.Sprintf(T("Seed %d"), g.sys.seedPick), float64(label.Min.X+label.Dx()/2),
		float64(label.Min.Y+(label.Dy()-lineH)/2), textBody, colGold, text.AlignCenter)
	hint := float64(label.Max.Y + 12)
	cx := float64(label.Min.X + label.Dx()/2)
	drawText(dst, T("Sol/Sağ ok: önceki/sonraki seed"), cx, hint, textBody, colDim, text.AlignCenter)
	drawText(dst, T("Aynı seed her zaman aynı haritayı verir."), cx, hint+lineH, textBody, colDim, text.AlignCenter)

	x, y := float64(seedInfoX), float64(seedTop)
	drawText(dst, m.Name, x, y, textBody, colGold, text.AlignStart)
	drawText(dst, m.Difficulty(), x, y+30, textBody, difficultyColor(m), text.AlignStart)
	drawText(dst, fmt.Sprintf(T("%d dalga"), m.Waves), x, y+54, textBody, colText, text.AlignStart)
	drawText(dst, fmt.Sprintf(T("%d altın"), m.StartMoney), x, y+78, textBody, colText, text.AlignStart)
	drawText(dst, fmt.Sprintf(T("Yol: %d karo"), pathTiles(m.Corners())), x, y+102, textBody, colText, text.AlignStart)
	ne, nx := m.GateCounts()
	gateClr := color.Color(colText)
	if ne+nx > 2 {
		gateClr = colWarn // birden fazla giriş/çıkış: savunması zor
	}
	drawText(dst, fmt.Sprintf(T("Giriş %d  Çıkış %d"), ne, nx), x, y+126, textBody, gateClr, text.AlignStart)
	g.drawCardBoss(dst, m, false, x, y+150)
	if best, ok := g.progress.Best[m.ID]; ok {
		drawText(dst, fmt.Sprintf(T("Kazanıldı (en iyi %d can)"), best), x, y+182, textBody, colGood, text.AlignStart)
		drawStarRow(dst, float32(x), float32(y+182+lineH+16), 11, g.mapStars(m))
	}
}

// difficultyColor, zorluk etiketinin rengi.
func difficultyColor(m MapDef) color.Color {
	return map[string]color.Color{T("Kolay"): colGood, T("Orta"): colGold, T("Zor"): colWarn, T("Çok Zor"): colElite}[m.Difficulty()]
}
