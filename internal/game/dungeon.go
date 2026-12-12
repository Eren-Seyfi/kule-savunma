package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
)

// Zindan teması (Theme.Dungeon): süsler aynı türlerle (DecorKind)
// serpilir ama başka çizilir. Ağaçların yerinde kasa, fıçı ve küpler;
// sonbahar ağaçlarının yerinde yanan mangallar; kayaların yerinde diken
// tuzakları; ot tutamlarının yerinde altın yığınları ya da meşaleler.
// Kasalar ve altınlar harita resmine bir kez çizilir; alevler ve
// tuzaklar canlıdır, her karede çizilir.

var (
	colDungeonEdge  = color.RGBA{28, 26, 40, 255} // yol kenarı: koyu taş
	colTrapPlate    = color.RGBA{36, 34, 50, 255} // diken tuzağının oturduğu plaka
	colTrapPlateRim = color.RGBA{64, 62, 86, 255}
)

const trapPlate = 52 // tuzak plakasının kenarı (piksel)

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
		case d.Kind == DecorTree:
			s := g.art.DungeonDecor
			drawSprite(dst, s.Frame(0, dungeonHash(d)%s.Frames(0)), pos, 0, 1, false, 1)
		case d.Kind == DecorRock:
			// Paketteki tuzak yalnızca delikler ve dikenler: zemine
			// gömülü bir plaka çizilmezse karo olarak okunmuyor.
			x, y := float32(pos.X-trapPlate/2), float32(pos.Y-trapPlate/2)
			vector.FillRect(dst, x, y, trapPlate, trapPlate, colTrapPlate, false)
			vector.StrokeRect(dst, x+1, y+1, trapPlate-2, trapPlate-2, 2, colTrapPlateRim, false)
		case d.Kind == DecorTuft && !torchDecor(d):
			s := g.art.DungeonLitter
			drawSprite(dst, s.Frame(0, dungeonHash(d)%s.Frames(0)), pos.Add(geom.Vec{Y: 8}), 0, 0.8, false, 1)
		}
	}
}

// Canlı süslerin hızı.
const (
	flameFrameTicks = 7  // alevin bir karesi
	trapFrameTicks  = 6  // tuzağın bir karesi
	trapCycle       = 24 // tuzağın bir turu (kare): diken çıkar, bekler, iner, bekler
)

// drawDungeonAnim, mangalları, meşaleleri ve diken tuzaklarını çizer.
// Saat gerçek zamanlıdır: oyun durunca da alevler yanar.
func (g *Game) drawDungeonAnim(dst *ebiten.Image, l *Level) {
	clock := g.sys.clock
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
		case d.Kind == DecorRock:
			s := g.art.Trap
			drawSprite(dst, s.Frame(0, trapFrame((clock/trapFrameTicks+phase)%trapCycle, s.Frames(0))), pos, 0, 1, false, 1)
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
