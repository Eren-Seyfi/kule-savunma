package game

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
)

// Dalga önizlemesi: dalgalar arasında her girişin "GİRİŞ" yazısının
// altında, o girişten çıkacak düşmanın görseli ve sayısı durur. Paneldeki
// "Sıradaki" satırı ne geleceğini söyler; bu kart da nereden geleceğini
// gösterir. Birden çok girişli haritada kuleyi nereye kuracağına bakarak
// karar verilir.

// entryCounts, w dalgasında her girişten kaç düşman çıkacağı. Oyun
// düşmanları rotalara sırayla dağıtır (bkz. spawned % len(Routes)) ve
// sayaç dalgadan dalgaya sürer: dalganın ilk düşmanı spawned. rotadan
// çıkar. Birden çok rota aynı girişi paylaşabildiği için sayılar girişte
// toplanır.
func entryCounts(l *Level, w WaveSpec, spawned int) map[gate]int {
	counts := map[gate]int{}
	n := len(l.Routes)
	for r := range n {
		in, _ := routeGates(l.Routes[r])
		// İlk düşmandan sayınca r. rota kaçıncı sırada? (0 = ilk düşman)
		k := ((r-spawned)%n + n) % n
		c := w.Count / n
		if k < w.Count%n {
			c++
		}
		counts[in] += c
	}
	return counts
}

// hasAirDefense, haritada uçanları vurabilen bir kule (kuruluyor olsa da) var mı?
func (g *Game) hasAirDefense() bool {
	for _, t := range g.towers {
		if !t.Kind.Support() && t.Kind.Spec().Hits&hitAir != 0 {
			return true
		}
	}
	return false
}

// Önizleme kartının ölçüleri.
const (
	previewIcon = 36
	previewPad  = 4
)

// drawWavePreview, sıradaki dalganın girişlerdeki kartlarını çizer.
// drawGateLabels ile aynı anda (dalga yokken) görünür.
func (g *Game) drawWavePreview(dst *ebiten.Image, pulse float32) {
	total := g.mapDef().Waves
	if g.wave >= total || g.mapIndex == testMapIndex {
		return
	}
	w := g.waveFor(g.wave + 1)
	spec := w.Kind.Spec()
	noAir := spec.Flying && !g.hasAirDefense()

	tag, tagClr := "", color.Color(colText)
	switch {
	case spec.Boss:
		tag, tagClr = "BOSS", colWarn
	case spec.Flying:
		tag, tagClr = "uçan", colAir
	}

	entries, _ := pathGates(g.level)
	counts := entryCounts(g.level, w, g.spawned)
	for _, gt := range entries {
		n := counts[gt]
		if n == 0 {
			continue
		}
		label := fmt.Sprintf("×%d", n)
		if tag != "" {
			label += " " + tag
		}
		tw, _ := text.Measure(label, uiFace, 0)
		cw := previewIcon + previewPad*3 + int(tw*textBody)
		ch := previewIcon + previewPad*2

		// Kart "GİRİŞ" yazısının hemen altında; harita altına taşacaksa üstünde.
		at := gt.pos.Add(gt.dir.Scale(TileSize))
		x := int(at.X) - cw/2
		y := int(at.Y) + lineH/2 + 8
		if y+ch > hudTop-2 {
			y = int(at.Y) - lineH/2 - 8 - ch
		}
		x = min(max(x, 2), ScreenWidth-cw-2)
		y = min(max(y, 2), hudTop-ch-2)
		r := image.Rect(x, y, x+cw, y+ch)

		border := color.Color(colEntry)
		if noAir {
			// Hava savunması yokken kart yanıp sönen uyarı rengindedir.
			border = color.NRGBA{colWarn.R, colWarn.G, colWarn.B, uint8(255 * pulse)}
		}
		vector.FillRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(cw), float32(ch), color.NRGBA{20, 16, 24, 210}, false)
		vector.StrokeRect(dst, float32(r.Min.X)+1, float32(r.Min.Y)+1, float32(cw)-2, float32(ch)-2, 2, border, false)

		icon := image.Rect(r.Min.X+previewPad, r.Min.Y+previewPad, r.Min.X+previewPad+previewIcon, r.Min.Y+previewPad+previewIcon)
		g.drawEnemyIcon(dst, w.Kind, icon)
		tx := float64(icon.Max.X + previewPad)
		ty := float64(r.Min.Y + ch/2 - lineH/2)
		drawText(dst, fmt.Sprintf("×%d", n), tx, ty, textBody, colText, text.AlignStart)
		if tag != "" {
			nw, _ := text.Measure(fmt.Sprintf("×%d ", n), uiFace, 0)
			drawText(dst, tag, tx+nw*textBody, ty, textBody, tagClr, text.AlignStart)
		}
		if noAir {
			below := geom.Vec{X: float64(r.Min.X + cw/2), Y: float64(r.Max.Y + 2)}
			if r.Max.Y+lineH+4 > hudTop {
				below.Y = float64(r.Min.Y - lineH - 2)
			}
			drawText(dst, "Hava kulen yok!", below.X, below.Y, textBody, colWarn, text.AlignCenter)
		}
	}
}
