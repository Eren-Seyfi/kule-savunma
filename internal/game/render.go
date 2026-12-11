package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Tüm renkler tek yerde: paleti değiştirmek oyunun havasını değiştirir.
var (
	colGrassA   = color.RGBA{86, 140, 70, 255}
	colGrassB   = color.RGBA{78, 130, 64, 255}
	colPath     = color.RGBA{176, 140, 92, 255}
	colPathEdge = color.RGBA{140, 106, 66, 255}
	colHUD      = color.RGBA{30, 30, 40, 255}
	colOverlay  = color.RGBA{0, 0, 0, 160}
	colOK       = color.RGBA{255, 255, 255, 60}
	colBad      = color.RGBA{255, 60, 60, 70}
	colRange    = color.RGBA{255, 255, 255, 90}
	colStone    = color.RGBA{120, 120, 130, 255}
	colStoneDk  = color.RGBA{80, 80, 90, 255}
	colArrow    = color.RGBA{200, 150, 60, 255}
	colCannon   = color.RGBA{50, 50, 60, 255}
	colEnemy    = color.RGBA{170, 60, 160, 255}
	colEnemyDk  = color.RGBA{110, 30, 100, 255}
	colHPBack   = color.RGBA{60, 0, 0, 255}
	colHP       = color.RGBA{80, 230, 80, 255}
	colWhite    = color.RGBA{255, 255, 255, 255}
	colBlack    = color.RGBA{0, 0, 0, 255}
	colBullet   = color.RGBA{255, 230, 120, 255}
	colBall     = color.RGBA{30, 30, 30, 255}
)

// Draw, ekranı çizer. Durumu değiştirmez; sadece okur.
func (g *Game) Draw(screen *ebiten.Image) {
	screen.DrawImage(g.mapLayer(), nil)
	g.drawHover(screen)

	for _, t := range g.towers {
		drawTower(screen, t)
	}
	for _, e := range g.enemies {
		drawEnemy(screen, e)
	}
	for _, p := range g.projectiles {
		drawProjectile(screen, p)
	}
	for _, fx := range g.effects {
		drawEffect(screen, fx)
	}

	g.drawHUD(screen)
}

// mapLayer, değişmeyen haritayı ilk çağrıda bir kez çizer ve saklar.
// Her karede yüzlerce kareyi yeniden çizmek yerine tek DrawImage yeter.
func (g *Game) mapLayer() *ebiten.Image {
	if g.mapImage != nil {
		return g.mapImage
	}
	img := ebiten.NewImage(GridW*TileSize, GridH*TileSize)
	for x := range GridW {
		for y := range GridH {
			px, py := float32(x*TileSize), float32(y*TileSize)
			if g.level.IsPath(x, y) {
				vector.FillRect(img, px, py, TileSize, TileSize, colPathEdge, false)
				vector.FillRect(img, px+2, py+2, TileSize-4, TileSize-4, colPath, false)
				continue
			}
			c := colGrassA
			if (x+y)%2 == 1 {
				c = colGrassB
			}
			vector.FillRect(img, px, py, TileSize, TileSize, c, false)
		}
	}
	g.mapImage = img
	return img
}

func (g *Game) drawHover(screen *ebiten.Image) {
	tx, ty := g.hoverTX, g.hoverTY
	if !inBounds(tx, ty) || g.gameOver {
		return
	}
	c := colBad
	if g.canBuild(tx, ty) {
		c = colOK
		ctr := tileCenter(tx, ty)
		vector.StrokeCircle(screen, float32(ctr.X), float32(ctr.Y),
			float32(g.selected.Spec().Range), 1, colRange, true)
	}
	vector.FillRect(screen, float32(tx*TileSize), float32(ty*TileSize), TileSize, TileSize, c, false)
}

func drawTower(screen *ebiten.Image, t *Tower) {
	x, y := float32(t.Pos.X), float32(t.Pos.Y)
	// Taş kaide
	vector.FillRect(screen, x-12, y-12, 24, 24, colStoneDk, false)
	vector.FillRect(screen, x-10, y-10, 20, 20, colStone, false)

	// Namlu: hedefe doğru döner
	bx := x + float32(math.Cos(t.Angle))*14
	by := y + float32(math.Sin(t.Angle))*14
	switch t.Kind {
	case TowerArrow:
		vector.StrokeLine(screen, x, y, bx, by, 3, colArrow, true)
		vector.FillCircle(screen, x, y, 6, colArrow, true)
	case TowerCannon:
		vector.StrokeLine(screen, x, y, bx, by, 6, colCannon, true)
		vector.FillCircle(screen, x, y, 8, colCannon, true)
	}
}

func drawEnemy(screen *ebiten.Image, e *Enemy) {
	x := float32(e.Pos.X)
	y := float32(e.Pos.Y + math.Sin(e.wobble)*1.5) // yürürken hafif zıplama
	vector.FillCircle(screen, x, y, 9, colEnemyDk, true)
	vector.FillCircle(screen, x, y, 7, colEnemy, true)
	// Gözler
	vector.FillCircle(screen, x-3, y-2, 2.5, colWhite, true)
	vector.FillCircle(screen, x+3, y-2, 2.5, colWhite, true)
	vector.FillCircle(screen, x-2.5, y-2, 1, colBlack, true)
	vector.FillCircle(screen, x+3.5, y-2, 1, colBlack, true)
	// Can barı
	const w = 18
	ratio := float32(e.HP / e.MaxHP)
	vector.FillRect(screen, x-w/2, y-15, w, 3, colHPBack, false)
	vector.FillRect(screen, x-w/2, y-15, w*ratio, 3, colHP, false)
}

func drawProjectile(screen *ebiten.Image, p *Projectile) {
	x, y := float32(p.Pos.X), float32(p.Pos.Y)
	if p.Kind == TowerCannon {
		vector.FillCircle(screen, x, y, 4, colBall, true)
		return
	}
	vector.FillCircle(screen, x, y, 2, colBullet, true)
}

func drawEffect(screen *ebiten.Image, fx *Effect) {
	a := float64(fx.Life) / float64(fx.MaxLife)
	c := color.RGBA{255, uint8(160 * a), 40, uint8(200 * a)}
	vector.StrokeCircle(screen, float32(fx.Pos.X), float32(fx.Pos.Y),
		float32(fx.Radius*(1.2-a*0.4)), 2, c, true)
}
