package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// maxStars, bir haritada alınabilecek en çok yıldız.
const maxStars = 3

// starsFor, kazanılan bir oyunun yıldızı (1..maxStars). lost, oyun
// boyunca kaybedilen can; start, oyunun başlangıç canı (Surlar dahil,
// her zaman > 0). Kazanmak her zaman en az 1 yıldız verir.
//
// Yıldız kalan cana değil kaybedilen cana bakar: yoksa hazine odasında
// Surlar'ı alan oyuncu aynı oyunla daha çok yıldız alırdı.
func starsFor(lost, start int) int {
	switch {
	case lost <= 0:
		return 3 // kusursuz: hiç can kaybedilmedi
	case lost*2 <= start:
		return 2 // canın en çok yarısı gitti
	}
	return 1
}

// mapStars, haritada alınmış en çok yıldız (kazanılmadıysa 0).
// Yıldızlardan önceki kayıtlarda sadece kalan can (Best) vardır: o
// zaferlerin yıldızı Surlar'sız başlangıç canına göre tahmin edilir.
func (g *Game) mapStars(m MapDef) int {
	if n, ok := g.progress.Stars[m.ID]; ok {
		return n
	}
	best, ok := g.progress.Best[m.ID]
	if !ok {
		return 0
	}
	start := startLives
	if m.StartLives > 0 {
		start = m.StartLives
	}
	return starsFor(max(0, start-best), start)
}

// totalStars, bölümlerde (seed haritaları hariç) toplanan yıldız ve
// alınabilecek en çok yıldız.
func (g *Game) totalStars() (got, all int) {
	for _, m := range maps {
		got += g.mapStars(m)
		all += maxStars
	}
	return got, all
}

var (
	colStar      = color.RGBA{255, 210, 70, 255}
	colStarEmpty = color.RGBA{70, 70, 90, 255}
	colStarEdge  = color.RGBA{90, 60, 10, 255}
)

// drawStar, (cx, cy) merkezli, dış yarıçapı r olan beş köşeli yıldız.
// Dolu değilse soluk çizilir: alınmamış yıldız da yerini belli etsin.
func drawStar(dst *ebiten.Image, cx, cy, r float32, filled bool) {
	var p vector.Path
	for i := range 10 {
		rad := r
		if i%2 == 1 {
			rad = r * 0.45
		}
		a := float64(i)*math.Pi/5 - math.Pi/2 // ilk köşe tepede
		x, y := cx+rad*float32(math.Cos(a)), cy+rad*float32(math.Sin(a))
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	p.Close()
	fill, edge := color.Color(colStar), color.Color(colStarEdge)
	if !filled {
		fill, edge = colStarEmpty, colPanel
	}
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(fill)
	vector.FillPath(dst, &p, &vector.FillOptions{}, op)
	op = &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(edge)
	vector.StrokePath(dst, &p, &vector.StrokeOptions{Width: 2, LineJoin: vector.LineJoinRound}, op)
}

// drawStarRow, n'si dolu maxStars yıldızı yan yana çizer. (x, cy) sıranın
// sol kenarının ortası; sıranın genişliği starRowW(r).
func drawStarRow(dst *ebiten.Image, x, cy, r float32, n int) {
	for i := range maxStars {
		drawStar(dst, x+r+float32(i)*r*2.2, cy, r, i < n)
	}
}

// starRowW, drawStarRow'un çizdiği sıranın genişliği.
func starRowW(r float32) float32 { return r*2 + float32(maxStars-1)*r*2.2 }
