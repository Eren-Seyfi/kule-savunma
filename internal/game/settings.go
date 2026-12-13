package game

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Ayarlar ekranı: her satırın solunda adı, sağında değeri ve düğmeleri.
// Ses satırlarında [-] %80 [+], aç/kapa satırlarında tek bir düğme.
const (
	setW       = 560 // kutunun genişliği
	setRowH    = 42
	setRowGap  = 8
	setHeaderH = 84  // başlığa ayrılan yükseklik
	setCtrlW   = 200 // sağdaki denetim alanının genişliği
	setStepW   = 48  // - / + düğmeleri
)

// settingRow, ayarlar ekranının bir satırı: bir ses düzeyi (volume), bir
// aç/kapa (toggle) ya da sırayla değişen bir seçenek (value + cycle).
type settingRow struct {
	label  string
	volume *int
	toggle *bool
	value  string
	cycle  func()
}

func (g *Game) settingRows() []settingRow {
	s := g.settings()
	return []settingRow{
		{label: T("Genel ses"), volume: &s.Master},
		{label: T("Müzik"), volume: &s.Music},
		{label: T("Efektler"), volume: &s.SFX},
		{label: T("Titreşim"), toggle: &s.Shake}, // ekran sarsıntısı + gamepad titreşimi
		{label: T("FPS göster"), toggle: &s.ShowFPS},
		{label: T("CPU göster"), toggle: &s.ShowCPU},
		{label: T("RAM göster"), toggle: &s.ShowRAM},
		{label: T("GPU göster"), toggle: &s.ShowGPU},
		{label: T("Dil"), value: languageSpecs[lang].Name, cycle: g.cycleLanguage},
	}
}

// settingsBox, kutunun dikdörtgeni (satırlar + "Geri" düğmesi).
func (g *Game) settingsBox() image.Rectangle {
	rows := len(g.settingRows()) + 1
	h := setHeaderH + rows*(setRowH+setRowGap) + 2*panelPad
	x, y := ScreenWidth/2-setW/2, hudTop/2-h/2
	return image.Rect(x, y, x+setW, y+h)
}

// settingRowRect, i. satırın alanı (kutunun iç kenarlarından içeride).
func (g *Game) settingRowRect(i int) image.Rectangle {
	b := g.settingsBox()
	y := b.Min.Y + setHeaderH + i*(setRowH+setRowGap)
	return image.Rect(b.Min.X+3*panelPad, y, b.Max.X-3*panelPad, y+setRowH)
}

func (g *Game) settingsButtons() []button {
	var bs []button
	for i, row := range g.settingRows() {
		r := g.settingRowRect(i)
		ctrl := image.Rect(r.Max.X-setCtrlW, r.Min.Y, r.Max.X, r.Max.Y)
		switch {
		case row.volume != nil:
			v := row.volume
			bs = append(bs,
				button{rect: image.Rect(ctrl.Min.X, r.Min.Y, ctrl.Min.X+setStepW, r.Max.Y), label: "-",
					enabled: *v > 0, action: func() { g.changeVolume(v, -volumeStep) }},
				button{rect: image.Rect(ctrl.Max.X-setStepW, r.Min.Y, ctrl.Max.X, r.Max.Y), label: "+",
					enabled: *v < 100, action: func() { g.changeVolume(v, volumeStep) }},
			)
		case row.toggle != nil:
			t := row.toggle
			label := T("Kapalı")
			if *t {
				label = T("Açık")
			}
			bs = append(bs, button{rect: ctrl, label: label, enabled: true, active: *t,
				action: func() { g.toggleSetting(t) }})
		case row.cycle != nil:
			bs = append(bs, button{rect: ctrl, label: row.value, keys: []ebiten.Key{ebiten.KeyL},
				enabled: true, action: row.cycle})
		}
	}
	back := g.settingRowRect(len(g.settingRows()))
	w := menuBtnW
	back = image.Rect(ScreenWidth/2-w/2, back.Min.Y, ScreenWidth/2+w/2, back.Max.Y)
	return append(bs, button{rect: back, label: T("Geri [Esc]"), keys: []ebiten.Key{ebiten.KeyBackspace},
		enabled: true, action: g.closeSettings})
}

// drawSettings, ayarlar kutusu, başlık, satır adları ve ses düzeyleri.
// Düğmeler settingsButtons'tan gelir.
func (g *Game) drawSettings(dst *ebiten.Image) {
	vector.FillRect(dst, 0, 0, ScreenWidth, ScreenHeight, colOverlay, false)
	b := g.settingsBox()
	x, y, w, h := float32(b.Min.X), float32(b.Min.Y), float32(b.Dx()), float32(b.Dy())
	vector.FillRect(dst, x, y, w, h, colPanel, false)
	vector.StrokeRect(dst, x+1, y+1, w-2, h-2, 3, colBorder, false)
	drawText(dst, T("Ayarlar"), ScreenWidth/2, float64(b.Min.Y+panelPad*2), textTitle, colGold, text.AlignCenter)

	for i, row := range g.settingRows() {
		r := g.settingRowRect(i)
		ty := float64(r.Min.Y + r.Dy()/2 - lineH/2)
		drawText(dst, row.label, float64(r.Min.X), ty, textBody, colText, text.AlignStart)
		if row.volume != nil {
			cx := float64(r.Max.X - setCtrlW/2)
			drawText(dst, fmt.Sprintf("%%%d", *row.volume), cx, ty, textBody, colGold, text.AlignCenter)
			// Doluluk çubuğu: değerin altında ince bir şerit.
			bw := float32(setCtrlW - 2*setStepW - 2*panelPad)
			bx, by := float32(cx)-bw/2, float32(r.Max.Y-6)
			vector.FillRect(dst, bx, by, bw, 3, colPanelHi, false)
			vector.FillRect(dst, bx, by, bw*float32(*row.volume)/100, 3, colGold, false)
		}
	}
}

// --- Kaynak göstergesi ------------------------------------------------------

// statsLines, ayarlarda açık olan gösterge satırları.
func (g *Game) statsLines() []string {
	s, st := g.settings(), g.sys.stats
	var lines []string
	if s.ShowFPS {
		lines = append(lines, fmt.Sprintf(T("FPS %.0f  TPS %.0f"), ebiten.ActualFPS(), ebiten.ActualTPS()))
	}
	if s.ShowCPU {
		lines = append(lines, fmt.Sprintf(T("CPU %%%.1f"), st.cpu))
	}
	if s.ShowRAM {
		label := T("RAM")
		if !st.memExact {
			label = T("RAM (Go)") // işletim sisteminden okunamadı: sadece Go'nun belleği
		}
		lines = append(lines, fmt.Sprintf(T("%s %.0f MB"), label, float64(st.mem)/(1<<20)))
	}
	if s.ShowGPU && st.gpuLib != "" {
		lines = append(lines, fmt.Sprintf(T("GPU %s  %.0f MB"), st.gpuLib, float64(st.gpuMem)/(1<<20)))
	}
	return lines
}

// drawStats, sağ üst köşede yarı saydam kutuda kaynak kullanımı. Test
// haritasında üst şeridin altına iner.
func (g *Game) drawStats(dst *ebiten.Image) {
	lines := g.statsLines()
	if len(lines) == 0 {
		return
	}
	const pad, scale = 6, textBody // piksel yazı tipi tam sayı katlarda keskin kalır
	const lh = lineH
	maxW := 0.0
	for _, l := range lines {
		w, _ := text.Measure(l, uiFace, 0)
		maxW = max(maxW, w*scale)
	}
	w, h := float32(maxW+2*pad), float32(float64(len(lines))*lh+2*pad)
	x, y := float32(ScreenWidth)-w-4, float32(4)
	if g.screen == screenPlaying && g.mapIndex == testMapIndex {
		y += testBarH
	}
	vector.FillRect(dst, x, y, w, h, color.NRGBA{0, 0, 0, 150}, false)
	for i, l := range lines {
		drawText(dst, l, float64(x+pad), float64(y+pad)+float64(i)*lh, scale, colGood, text.AlignStart)
	}
}
