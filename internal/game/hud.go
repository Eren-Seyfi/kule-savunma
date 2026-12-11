package game

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// drawUI, haritanın üstündeki her şeyi çizer: alt panel, bildirim ve
// ekrana göre menü kutusu.
func (g *Game) drawUI(dst *ebiten.Image) {
	g.drawPanel(dst)
	if g.messageTimer > 0 && (g.screen == screenPlaying || g.screen == screenVictory) {
		g.drawToast(dst, g.message)
	}

	switch g.screen {
	case screenMenu:
		g.drawMenu(dst, "Kule Savunma", "Yolu koru, dalgaları durdur!", nil)
	case screenHelp:
		g.drawMenu(dst, "Nasıl Oynanır?", "", helpLines)
	case screenMapSelect:
		vector.FillRect(dst, 0, 0, ScreenWidth, ScreenHeight, colOverlay, false)
		drawText(dst, "Harita Seç", ScreenWidth/2, 40, textTitle, colGold, text.AlignCenter)
	case screenPaused:
		g.drawMenu(dst, "Duraklatıldı",
			fmt.Sprintf("%s - Dalga %d/%d", g.mapDef().Name, g.wave, g.mapDef().Waves), nil)
	case screenGameOver:
		g.drawMenu(dst, "Oyun Bitti", fmt.Sprintf("%d. dalgaya kadar dayandın", g.wave), nil)
	case screenVictory:
		g.drawMenu(dst, "Zafer!", fmt.Sprintf("%s kazanıldı, %d can kaldı", g.mapDef().Name, g.lives), nil)
	}
	for _, b := range g.buttons() {
		g.drawButton(dst, b)
	}
}

var helpLines = []string{
	"Sol tık / [1] [2]: kule seç, haritaya kur",
	"Sol tık kuleye: seç  -  [U] yükselt, [S] sat",
	"Sağ tık / Esc: iptal  -  Esc: menü",
	"Boşluk: sıradaki dalgayı başlat",
	"Okçu havayı da vurur, mancınık sadece yeri.",
	"Ağaç ve kayaların üstüne kule kurulamaz.",
}

// drawMenu, ekranın ortasına başlıklı bir kutu çizer; düğmeler
// buttons()'tan gelir. lines verilirse başlığın altına yazılır.
func (g *Game) drawMenu(dst *ebiten.Image, title, subtitle string, lines []string) {
	vector.FillRect(dst, 0, 0, ScreenWidth, ScreenHeight, colOverlay, false)

	n := len(g.buttons())
	w, h := menuW, menuHeight(n, len(lines))
	if lines != nil {
		w = 720
	}
	// Uzun alt yazı kutudan taşmasın.
	sw, _ := text.Measure(subtitle, uiFace, 0)
	w = max(w, int(sw*textBody)+4*panelPad)
	x, y := ScreenWidth/2-w/2, menuTop(n, len(lines))
	vector.FillRect(dst, float32(x), float32(y), float32(w), float32(h), colPanel, false)
	vector.StrokeRect(dst, float32(x)+1, float32(y)+1, float32(w)-2, float32(h)-2, 3, colBorder, false)

	cx := float64(ScreenWidth / 2)
	drawText(dst, title, cx, float64(y+panelPad*2), textTitle, colGold, text.AlignCenter)
	if subtitle != "" {
		drawText(dst, subtitle, cx, float64(y+panelPad*2+12*textTitle+12), textBody, colDim, text.AlignCenter)
	}
	ly := float64(y + panelPad*2 + 12*textTitle + 12)
	for _, l := range lines {
		drawText(dst, l, float64(x+panelPad*3), ly, textBody, colText, text.AlignStart)
		ly += menuLineH
	}
}

// drawToast, ekranın üst ortasında kısa bir bildirim.
func (g *Game) drawToast(dst *ebiten.Image, msg string) {
	w, _ := text.Measure(msg, uiFace, 0)
	w = w*textBody + 32
	x := float32(ScreenWidth)/2 - float32(w)/2
	vector.FillRect(dst, x, 12, float32(w), lineH+16, color.RGBA{0, 0, 0, 170}, false)
	drawText(dst, msg, ScreenWidth/2, 20, textBody, colText, text.AlignCenter)
}

// drawPanel, alt bilgi panelinin arka planını ve yazılarını çizer.
func (g *Game) drawPanel(dst *ebiten.Image) {
	vector.FillRect(dst, 0, hudTop, ScreenWidth, hudHeight, colPanel, false)
	vector.StrokeLine(dst, 0, hudTop+1, ScreenWidth, hudTop+1, 2, colBorder, false)
	for _, x := range []float32{col2X - panelPad, col3X - panelPad} {
		vector.StrokeLine(dst, x, hudTop+panelPad, x, ScreenHeight-panelPad, 1, colBorder, false)
	}

	// 1. sütun: kaynaklar (kule düğmeleri buttons()'ta).
	y := float64(hudTop + panelPad)
	drawText(dst, fmt.Sprintf("Altın %d", g.money), col1X, y, textBody, colGold, text.AlignStart)
	livesClr := color.Color(colText)
	if g.lives <= 5 {
		livesClr = colWarn
	}
	drawText(dst, fmt.Sprintf("Can %d", g.lives), col1X+176, y, textBody, livesClr, text.AlignStart)
	drawText(dst, fmt.Sprintf("Dalga %d/%d", g.wave, g.mapDef().Waves), col1X+284, y, textBody, colText, text.AlignStart)

	g.drawWaveInfo(dst)
	g.drawSelectionInfo(dst)
}

// drawWaveInfo, 2. sütun: sürmekte olan ya da sıradaki dalganın bilgisi.
func (g *Game) drawWaveInfo(dst *ebiten.Image) {
	x, y := float64(col2X), float64(hudTop+panelPad)
	if g.waveActive {
		w := g.waveSpec
		elapsed := g.waveTicks / TPS
		drawText(dst, fmt.Sprintf("Dalga %d sürüyor", g.wave), x, y, textBody, colGold, text.AlignStart)
		g.drawEnemyLine(dst, w, fmt.Sprintf("Kalan %d / %d", g.enemiesLeft(), w.Count), x, y+lineH)
		drawText(dst, fmt.Sprintf("Süre %d sn  (en çok ~%.0f sn)", elapsed, w.Duration(g.level.PathLength)),
			x, y+2*lineH, textBody, colDim, text.AlignStart)
		return
	}
	total := g.mapDef().Waves
	if g.wave >= total {
		drawText(dst, "Bütün dalgalar atlatıldı!", x, y, textBody, colGood, text.AlignStart)
		return
	}
	next := g.waveFor(g.wave + 1)
	title := fmt.Sprintf("Sıradaki: Dalga %d", g.wave+1)
	if g.wave+1 == total {
		title += " (son!)"
	}
	drawText(dst, title, x, y, textBody, colGold, text.AlignStart)
	g.drawEnemyLine(dst, next, fmt.Sprintf("%d ×", next.Count), x, y+lineH)
	drawText(dst, fmt.Sprintf("Can %.0f  ~%.0f sn  +%d altın", next.EnemyHP, next.Duration(g.level.PathLength), next.ClearBonus),
		x, y+2*lineH, textBody, colDim, text.AlignStart)
}

// drawEnemyLine: "<önek> <düşman adı> (uçan)" satırı, adın rengi
// uçanlarda mavi.
func (g *Game) drawEnemyLine(dst *ebiten.Image, w WaveSpec, prefix string, x, y float64) {
	spec := w.Kind.Spec()
	drawText(dst, prefix, x, y, textBody, colText, text.AlignStart)
	pw, _ := text.Measure(prefix+" ", uiFace, 0)
	name, clr := spec.Name, color.Color(colText)
	if spec.Flying {
		name, clr = name+" (uçan)", colAir
	}
	drawText(dst, name, x+pw*textBody, y, textBody, clr, text.AlignStart)
}

// drawSelectionInfo, 3. sütun: seçili kule, kurma modu ya da ipucu.
func (g *Game) drawSelectionInfo(dst *ebiten.Image) {
	x, y := float64(col3X), float64(hudTop+panelPad)
	switch {
	case g.selected != nil:
		t := g.selected
		s := t.Stats()
		drawText(dst, fmt.Sprintf("%s  Seviye %s", t.Kind.Spec().Name, roman(t.Level+1)), x, y, textBody, colGold, text.AlignStart)
		perSec := float64(TPS) / float64(s.Cooldown)
		line := fmt.Sprintf("Hasar %.0f  Menzil %.1f  %.1f/sn", s.Damage, s.Range/TileSize, perSec)
		drawText(dst, line, x, y+lineH+4, textBody, colText, text.AlignStart)
	case g.building:
		spec := g.buildKind.Spec()
		drawText(dst, spec.Name+" kuruluyor", x, y, textBody, colGold, text.AlignStart)
		drawText(dst, "Sol tık: kur   Sağ tık: iptal", x, y+lineH+4, textBody, colText, text.AlignStart)
		target := "Hedef: sadece yer"
		if spec.HitsAir {
			target = "Hedef: yer + hava"
		}
		drawText(dst, target, x, y+2*(lineH+4), textBody, colDim, text.AlignStart)
	default:
		drawText(dst, "Kuleye tıkla: seç", x, y+lineH+4, textBody, colDim, text.AlignStart)
		drawText(dst, "Esc: menü", x, y+2*(lineH+4), textBody, colDim, text.AlignStart)
	}
}

func roman(n int) string {
	return [...]string{"", "I", "II", "III", "IV", "V"}[n]
}

// drawTowerIcon, kule düğmesinin solundaki küçük kule resmi.
func (g *Game) drawTowerIcon(dst *ebiten.Image, kind TowerKind, r image.Rectangle) {
	if g.art == nil {
		return
	}
	art := g.towerArt(kind)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(0.5, 0.5) // 64×128 → 32×64
	op.GeoM.Translate(float64(r.Min.X+12), float64(r.Min.Y+r.Dy()/2-32))
	dst.DrawImage(art.Base.Frame(0, 0), op)
	w := art.Weapons[0].Frame(0, 0)
	op = &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-48, -48)
	op.GeoM.Scale(0.5, 0.5)
	op.GeoM.Translate(float64(r.Min.X+12+16), float64(r.Min.Y+r.Dy()/2-32+28))
	dst.DrawImage(w, op)
}

// drawMapCard, harita seçim kartının içeriği: solda küçük harita, sağda
// zorluk ve bilgiler, altta açıklama. Kilitli harita soluk çizilir ve
// açıklama yerine nasıl açılacağı yazar.
func (g *Game) drawMapCard(dst *ebiten.Image, i int, r image.Rectangle) {
	m := maps[i]
	locked := !g.unlocked(i)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(r.Min.X+12), float64(r.Min.Y+12))
	if locked {
		op.ColorScale.Scale(0.3, 0.3, 0.35, 1)
	}
	preview := g.mapPreview(i)
	dst.DrawImage(preview, op)
	if locked {
		pb := preview.Bounds()
		drawText(dst, "KİLİTLİ", float64(r.Min.X+12+pb.Dx()/2), float64(r.Min.Y+12+pb.Dy()/2-lineH/2),
			textBody, colText, text.AlignCenter)
	}

	nameClr, infoClr := color.Color(colGold), color.Color(colText)
	diffClr := map[string]color.Color{"Kolay": colGood, "Orta": colGold, "Zor": colWarn}[m.Difficulty()]
	if locked {
		nameClr, infoClr, diffClr = colDim, colDim, colDim
	}
	x, y := float64(r.Min.X+228), float64(r.Min.Y+12)
	drawText(dst, m.Name, x, y, textBody, nameClr, text.AlignStart)
	drawText(dst, m.Difficulty(), x, y+30, textBody, diffClr, text.AlignStart)
	drawText(dst, fmt.Sprintf("%d dalga", m.Waves), x, y+60, textBody, infoClr, text.AlignStart)
	drawText(dst, fmt.Sprintf("%d altın", m.StartMoney), x, y+86, textBody, infoClr, text.AlignStart)

	x = float64(r.Min.X + 12)
	bottom := float64(r.Min.Y + 164)
	if locked {
		drawText(dst, "Açmak için: "+maps[i-1].Name, x, float64(r.Min.Y+134), textBody, colWarn, text.AlignStart)
		return
	}
	drawText(dst, m.Desc, x, float64(r.Min.Y+134), textBody, colDim, text.AlignStart)
	if mapHotkeys(i) != nil {
		drawText(dst, fmt.Sprintf("[%d] seç", i+1), x, bottom, textBody, colDim, text.AlignStart)
	}
	if best, ok := g.progress.Best[m.ID]; ok {
		drawText(dst, fmt.Sprintf("Kazanıldı (en iyi %d can)", best), float64(r.Max.X-12), bottom,
			textBody, colGood, text.AlignEnd)
	}
}
