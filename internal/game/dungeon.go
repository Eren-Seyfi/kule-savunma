package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
)

// Zindan teması (Theme.Dungeon): duvar örgüsü zemin, döşeme taşı yol.
// Süsler aynı türlerle (DecorKind) serpilir ama başka çizilir: ağaç ve
// kayaların yerinde kasa, fıçı ve küp yığınları; sonbahar ağaçlarının
// yerinde yanan mangallar; ot tutamlarının yerinde altın yığınları ya da
// meşaleler. Diken tuzakları yolun düz kısımlarındaki döşemelere gömülüdür
// (sadece süs: düşmana dokunmaz). Kasalar ve altınlar harita resmine bir
// kez çizilir; alevler, ışıkları ve tuzaklar canlıdır, her karede çizilir.

var colDungeonEdge = color.RGBA{24, 22, 34, 255} // yol kenarı: duvarın gölgesi

// dungeonHash, süs için karoya bağlı sabit bir sayı: aynı harita hep
// aynı kasayı aynı yere koyar.
func dungeonHash(d Decor) int { return d.TX*31 + d.TY*17 + d.Variant*7 }

// torchDecor, ot tutamı yerine meşale mi yanacak (yoksa altın yığını)?
func torchDecor(d Decor) bool { return d.Kind == DecorTuft && dungeonHash(d)%3 == 0 }

// drawDungeonDecor, zindanın durağan süslerini harita resmine çizer.
func (g *Game) drawDungeonDecor(dst *ebiten.Image, l *Level) {
	for _, d := range l.Decor {
		pos := tileCenter(d.TX, d.TY)
		switch {
		case d.Kind == DecorTree || d.Kind == DecorRock:
			s := g.art.DungeonDecor
			drawSprite(dst, s.Frame(0, dungeonHash(d)%s.Frames(0)), pos, 0, 1, false, 1)
		case d.Kind == DecorTuft && !torchDecor(d):
			s := g.art.DungeonLitter
			drawSprite(dst, s.Frame(0, dungeonHash(d)%s.Frames(0)), pos.Add(geom.Vec{Y: 8}), 0, 0.8, false, 1)
		}
	}
}

// trapTile, yol karosunda diken tuzağı var mı? Sadece yolun düz
// kısımlarında (köşe yayında tuzak yola sığmaz), seyrek ve tohuma bağlı.
func trapTile(l *Level, x, y int) bool {
	if !l.IsPath(x, y) || (x*7+y*13)%9 != 0 {
		return false
	}
	across := l.IsPath(x-1, y) && l.IsPath(x+1, y) && !l.IsPath(x, y-1) && !l.IsPath(x, y+1)
	down := l.IsPath(x, y-1) && l.IsPath(x, y+1) && !l.IsPath(x-1, y) && !l.IsPath(x+1, y)
	return across || down
}

// Canlı süslerin hızı ve ışıkları.
const (
	flameFrameTicks = 7    // alevin bir karesi
	trapFrameTicks  = 6    // tuzağın bir karesi
	trapCycle       = 24   // tuzağın bir turu (kare): diken çıkar, bekler, iner, bekler
	trapScale       = 0.75 // tuzak yolun içinde kalsın (64 → 48 piksel)
	brazierLight    = 96   // mangal ışığının yarıçapı (piksel)
	torchLight      = 64   // meşale ışığının yarıçapı
	lightTexSize    = 128  // ışık dokusunun kenarı
)

// lightTexture, ortası beyaz, kenara doğru yumuşakça sönen daire. Ek
// karışımla (BlendLighter) çizilince altındaki zemini aydınlatır.
func (g *Game) lightTexture() *ebiten.Image {
	if g.sys.light != nil {
		return g.sys.light
	}
	const n = lightTexSize
	pix := make([]byte, n*n*4)
	for y := range n {
		for x := range n {
			dx, dy := (float64(x)+0.5)/n*2-1, (float64(y)+0.5)/n*2-1
			a := math.Max(0, 1-math.Hypot(dx, dy))
			v := byte(255 * a * a) // önceden çarpılmış alfa: renk = alfa
			i := (y*n + x) * 4
			pix[i], pix[i+1], pix[i+2], pix[i+3] = v, v, v, v
		}
	}
	g.sys.light = ebiten.NewImage(n, n)
	g.sys.light.WritePixels(pix)
	return g.sys.light
}

// drawLight, pos merkezli, radius yarıçaplı sıcak bir ışık çizer.
// Parlaklık zamanla hafifçe titrer (her ışık kendi evresinde).
func (g *Game) drawLight(dst *ebiten.Image, pos geom.Vec, radius float64, phase int) {
	t := float64(g.sys.clock+phase*13) / 9
	flicker := 0.5 + 0.08*math.Sin(t) + 0.05*math.Sin(t*2.7+1)
	op := &ebiten.DrawImageOptions{Blend: ebiten.BlendLighter}
	s := 2 * radius / lightTexSize
	op.GeoM.Scale(s, s)
	op.GeoM.Translate(pos.X-radius, pos.Y-radius)
	op.ColorScale.Scale(float32(1*flicker), float32(0.55*flicker), float32(0.22*flicker), float32(flicker))
	dst.DrawImage(g.lightTexture(), op)
}

// drawDungeonAnim, ışıkları, mangalları, meşaleleri ve diken tuzaklarını
// çizer. Saat gerçek zamanlıdır: oyun durunca da alevler yanar.
func (g *Game) drawDungeonAnim(dst *ebiten.Image, l *Level) {
	clock := g.sys.clock
	for x := range GridW {
		for y := range GridH {
			if trapTile(l, x, y) {
				s := g.art.Trap
				f := trapFrame((clock/trapFrameTicks+x*5+y*3)%trapCycle, s.Frames(0))
				drawSprite(dst, s.Frame(0, f), tileCenter(x, y), 0, trapScale, false, 1)
			}
		}
	}
	// Önce bütün ışıklar (zemini aydınlatır), sonra alevler.
	for _, d := range l.Decor {
		switch {
		case d.Kind == DecorAutumnTree:
			g.drawLight(dst, tileCenter(d.TX, d.TY), brazierLight, dungeonHash(d))
		case torchDecor(d):
			g.drawLight(dst, tileCenter(d.TX, d.TY), torchLight, dungeonHash(d))
		}
	}
	for _, d := range l.Decor {
		pos := tileCenter(d.TX, d.TY)
		phase := dungeonHash(d) // komşu alevler aynı anda titreşmesin
		switch {
		case d.Kind == DecorAutumnTree:
			s := g.art.Brazier
			drawSprite(dst, s.Frame(0, (clock/flameFrameTicks+phase)%s.Frames(0)), pos, 0, 0.75, false, 1)
		case torchDecor(d):
			s := g.art.Torch
			drawSprite(dst, s.Frame(0, (clock/flameFrameTicks+phase)%s.Frames(0)), pos, 0, 1, false, 1)
		}
	}
}

// trapFrame, tuzağın turundaki t. adımın karesi: diken kalkar (0..n-1),
// bir süre dikili durur, iner, sonra yerde bekler.
func trapFrame(t, n int) int {
	switch {
	case t < n:
		return t
	case t < 2*n:
		return n - 1
	case t < 3*n-1:
		return 3*n - 2 - t
	}
	return 0
}
