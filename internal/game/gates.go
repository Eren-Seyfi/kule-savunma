package game

import (
	"image/color"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
)

// Yolun giriş ve çıkış işaretleri. Haritalar seed'den üretildiği için
// düşmanın nereden gelip nereye kaçtığı her haritada başka; oklar bunu
// bir bakışta gösterir. Oklar harita resmine (ve önizlemelere) çizilir,
// yazılar dalgalar arasında, oyuncu plan yaparken görünür.
var (
	colEntry = color.RGBA{235, 70, 60, 255}  // düşmanların geldiği yer
	colExit  = color.RGBA{255, 205, 70, 255} // kaçarlarsa can götürdükleri yer
	colGateO = color.RGBA{40, 20, 20, 220}   // okların koyu kenarı
)

// gate, yolun bir ucu: harita kenarındaki karonun merkezi ve düşmanın o
// karodaki yürüme yönü (birim vektör).
type gate struct {
	pos, dir geom.Vec
}

// routeGates, bir rotanın giriş ve çıkış karoları. Rotanın ilk ve son
// noktası harita dışında olduğundan bir karo içeri kayılır.
func routeGates(r Route) (entry, exit gate) {
	wps := r.Waypoints
	in := wps[1].Sub(wps[0]).Normalize()
	out := wps[len(wps)-1].Sub(wps[len(wps)-2]).Normalize()
	entry = gate{pos: wps[0].Add(in.Scale(TileSize)), dir: in}
	exit = gate{pos: wps[len(wps)-1].Sub(out.Scale(TileSize)), dir: out}
	return entry, exit
}

// pathGates, haritanın bütün girişleri ve çıkışları (her biri bir kez;
// rotalar giriş ve çıkışları paylaşır).
func pathGates(l *Level) (entries, exits []gate) {
	for _, r := range l.Routes {
		in, out := routeGates(r)
		if !slices.Contains(entries, in) {
			entries = append(entries, in)
		}
		if !slices.Contains(exits, out) {
			exits = append(exits, out)
		}
	}
	return entries, exits
}

// drawGateArrows, her giriş ve çıkış karosuna yürüme yönünü gösteren
// ikişer ok başı çizer.
func drawGateArrows(dst *ebiten.Image, l *Level) {
	entries, exits := pathGates(l)
	for _, gt := range entries {
		drawChevrons(dst, gt, colEntry)
	}
	for _, gt := range exits {
		drawChevrons(dst, gt, colExit)
	}
}

func drawChevrons(dst *ebiten.Image, gt gate, clr color.Color) {
	const (
		size    = 12 // ok başının yarı genişliği
		spacing = 18 // iki ok başı arası
	)
	side := geom.Vec{X: -gt.dir.Y, Y: gt.dir.X}
	var path vector.Path
	for _, k := range []float64{-0.5, 0.5} {
		tip := gt.pos.Add(gt.dir.Scale(k*spacing + size/2))
		back := tip.Sub(gt.dir.Scale(size))
		a, b := back.Add(side.Scale(size)), back.Sub(side.Scale(size))
		path.MoveTo(float32(a.X), float32(a.Y))
		path.LineTo(float32(tip.X), float32(tip.Y))
		path.LineTo(float32(b.X), float32(b.Y))
	}
	stroke := func(width float32, c color.Color) {
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(c)
		vector.StrokePath(dst, &path, &vector.StrokeOptions{
			Width: width, LineJoin: vector.LineJoinRound, LineCap: vector.LineCapRound,
		}, op)
	}
	stroke(11, colGateO)
	stroke(6, clr)
}

// drawGateLabels, dalga yokken giriş ve çıkışın yanında yavaşça yanıp
// sönen "GİRİŞ" ve "ÇIKIŞ" yazıları. Yazı, ok karosundan bir karo içeride
// durur: kenara yapışmasın ve okları örtmesin.
func (g *Game) drawGateLabels(dst *ebiten.Image) {
	if g.waveActive || g.screen != screenPlaying {
		return
	}
	entries, exits := pathGates(g.level)
	pulse := float32(0.75 + 0.25*math.Sin(float64(ebiten.Tick())*2*math.Pi/TPS))
	for _, gt := range entries {
		drawGateLabel(dst, gt.pos.Add(gt.dir.Scale(TileSize)), T("GİRİŞ"), colEntry, pulse)
	}
	for _, gt := range exits {
		drawGateLabel(dst, gt.pos.Sub(gt.dir.Scale(TileSize)), T("ÇIKIŞ"), colExit, pulse)
	}
	g.drawWavePreview(dst, pulse)
}

func drawGateLabel(dst *ebiten.Image, at geom.Vec, label string, clr color.RGBA, alpha float32) {
	w, _ := text.Measure(label, uiFace, 0)
	w *= textBody
	const pad = 4
	x, y := float32(at.X-w/2-pad), float32(at.Y-lineH/2-pad)
	bw, bh := float32(w+2*pad), float32(lineH+2*pad)
	vector.FillRect(dst, x, y, bw, bh, color.NRGBA{20, 16, 24, uint8(200 * alpha)}, false)
	vector.StrokeRect(dst, x+1, y+1, bw-2, bh-2, 2, clr, false)
	c := color.NRGBA{clr.R, clr.G, clr.B, uint8(255 * alpha)}
	drawText(dst, label, at.X, at.Y-lineH/2, textBody, c, text.AlignCenter)
}
