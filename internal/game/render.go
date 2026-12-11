package game

import (
	"image/color"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/Eren-Seyfi/kule-savunma/internal/assets"
	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
)

// Arayüz renkleri (görsellerin dışında kalan her şey).
var (
	colHUD      = color.RGBA{30, 30, 40, 255}
	colOverlay  = color.RGBA{0, 0, 0, 160}
	colOK       = color.RGBA{255, 255, 255, 50}
	colBad      = color.RGBA{255, 60, 60, 70}
	colRange    = color.RGBA{255, 255, 255, 110}
	colHPBorder = color.RGBA{20, 10, 10, 255}
	colHPBack   = color.RGBA{90, 20, 20, 255}
	colHP       = color.RGBA{80, 230, 80, 255}
)

// animFrameTicks: döngüsel animasyonlarda (yürüme, mermi) bir karenin
// ekranda kaldığı tick sayısı. 6 tick = saniyede 10 kare.
const animFrameTicks = 6

// Karo setinde kullanılan karoların (sütun, satır) konumu, 64'lük ızgarada.
// Yol karoları setteki halka biçimli parçadan alınır.
var (
	tileGrass     = [2]int{2, 1}
	tilePathH     = [2]int{12, 1}
	tilePathV     = [2]int{11, 2}
	tileDownRight = [2]int{11, 1} // aşağı ve sağa bağlanan köşe
	tileDownLeft  = [2]int{14, 1}
	tileUpRight   = [2]int{11, 4}
	tileUpLeft    = [2]int{14, 4}
)

// Draw, ekranı çizer. Durumu değiştirmez; sadece okur.
func (g *Game) Draw(screen *ebiten.Image) {
	if g.art == nil {
		return // görselsiz oyun (testler) çizilemez
	}
	screen.DrawImage(g.mapLayer(), nil)
	g.drawHoverTile(screen)

	for _, c := range g.corpses {
		g.drawEnemySprite(screen, c.Kind, c.Pos, c.Dir, assets.AnimDeath, c.Age)
	}
	g.drawSorted(screen)
	for _, p := range g.projectiles {
		g.drawProjectile(screen, p)
	}
	for _, fx := range g.effects {
		g.drawEffect(screen, fx)
	}
	g.drawHoverRange(screen)

	g.drawHUD(screen)
}

// drawSorted, kuleleri ve düşmanları yukarıdan aşağıya (Y'ye göre)
// sıralayıp çizer. Kule kaidesi bir üst karoya taşdığı için, arkadan
// geçen düşman kulenin altında kalmalıdır ("ressam algoritması").
func (g *Game) drawSorted(screen *ebiten.Image) {
	type item struct {
		y    float64
		draw func()
	}
	items := make([]item, 0, len(g.towers)+len(g.enemies)+1)
	for _, t := range g.towers {
		items = append(items, item{t.Pos.Y + TileSize/2, func() { g.drawTower(screen, t, 1) }})
	}
	for _, e := range g.enemies {
		items = append(items, item{e.Pos.Y, func() {
			g.drawEnemySprite(screen, e.Kind, e.Pos, e.Dir, assets.AnimWalk, e.Age)
			drawHPBar(screen, e)
		}})
	}
	if ghost := g.ghostTower(); ghost != nil {
		items = append(items, item{ghost.Pos.Y + TileSize/2, func() { g.drawTower(screen, ghost, 0.5) }})
	}
	slices.SortStableFunc(items, func(a, b item) int {
		switch {
		case a.y < b.y:
			return -1
		case a.y > b.y:
			return 1
		}
		return 0
	})
	for _, it := range items {
		it.draw()
	}
}

// mapLayer, değişmeyen haritayı ilk çağrıda bir kez çizer ve saklar.
// Her karede 220 karoyu yeniden çizmek yerine tek DrawImage yeter.
func (g *Game) mapLayer() *ebiten.Image {
	if g.mapImage != nil {
		return g.mapImage
	}
	img := ebiten.NewImage(GridW*TileSize, GridH*TileSize)
	for x := range GridW {
		for y := range GridH {
			t := tileGrass
			if g.level.IsPath(x, y) {
				t = pathTile(g.level.Links(x, y))
			}
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(float64(x*TileSize), float64(y*TileSize))
			img.DrawImage(g.art.Tiles.Frame(t[1], t[0]), op)
		}
	}
	g.mapImage = img
	return img
}

// pathTile, bağlantı maskesine uyan yol karosunu seçer.
func pathTile(links uint8) [2]int {
	has := func(m uint8) bool { return links&m == m }
	switch {
	case has(LinkDown | LinkRight):
		return tileDownRight
	case has(LinkDown | LinkLeft):
		return tileDownLeft
	case has(LinkUp | LinkRight):
		return tileUpRight
	case has(LinkUp | LinkLeft):
		return tileUpLeft
	case links&(LinkUp|LinkDown) != 0:
		return tilePathV
	}
	return tilePathH
}

// --- Fare imleci -------------------------------------------------------

func (g *Game) hoverValid() bool {
	return inBounds(g.hoverTX, g.hoverTY) && !g.gameOver
}

// ghostTower, kurulabilecek kareye seçili kulenin yarı saydam önizlemesi.
func (g *Game) ghostTower() *Tower {
	if !g.hoverValid() || !g.canBuild(g.hoverTX, g.hoverTY) {
		return nil
	}
	return NewTower(g.selected, g.hoverTX, g.hoverTY)
}

func (g *Game) drawHoverTile(screen *ebiten.Image) {
	if !g.hoverValid() {
		return
	}
	c := colBad
	if g.canBuild(g.hoverTX, g.hoverTY) {
		c = colOK
	}
	vector.FillRect(screen, float32(g.hoverTX*TileSize), float32(g.hoverTY*TileSize),
		TileSize, TileSize, c, false)
}

func (g *Game) drawHoverRange(screen *ebiten.Image) {
	if !g.hoverValid() || !g.canBuild(g.hoverTX, g.hoverTY) {
		return
	}
	ctr := tileCenter(g.hoverTX, g.hoverTY)
	vector.StrokeCircle(screen, float32(ctr.X), float32(ctr.Y),
		float32(g.selected.Spec().Range), 2, colRange, true)
}

// --- Varlıklar ---------------------------------------------------------

// towerArt / enemyArt: oyun türlerini görsellere bağlayan tek yer.
func (g *Game) towerArt(k TowerKind) *assets.Tower {
	switch k {
	case TowerCannon:
		return &g.art.Cannon
	default:
		return &g.art.Arrow
	}
}

func (g *Game) enemyArt(k EnemyKind) *assets.Enemy {
	switch k {
	case EnemyScorpion:
		return &g.art.Scorpion
	case EnemyFirebug:
		return &g.art.Firebug
	case EnemyMagmaCrab:
		return &g.art.MagmaCrab
	default:
		return &g.art.Leafbug
	}
}

func (g *Game) drawTower(screen *ebiten.Image, t *Tower, alpha float32) {
	art := g.towerArt(t.Kind)

	// Kaide: alt kenarı karonun alt kenarına hizalı, yukarı taşar.
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(t.TX*TileSize), float64((t.TY+1)*TileSize-art.Base.FrameH))
	op.ColorScale.ScaleAlpha(alpha)
	screen.DrawImage(art.Base.Frame(0, 0), op) // 0. sütun = seviye I

	// Silah: atıştan sonra animasyon bir kez oynar, sonra 0. karede bekler.
	n := art.Weapon.Frames(0)
	frame := 0
	if t.FireAge < fireAnimTicks {
		frame = t.FireAge * n / fireAnimTicks
	}
	// Sprite yukarı bakıyor; açı 0 sağı gösterdiği için +90° döndürüyoruz.
	drawSprite(screen, art.Weapon.Frame(0, frame), t.WeaponPos(), t.Angle+math.Pi/2, 1, false, alpha)
}

func (g *Game) drawEnemySprite(screen *ebiten.Image, kind EnemyKind, pos, dir geom.Vec, anim, age int) {
	art := g.enemyArt(kind)
	face, flip := facing(dir, art.SideFacesLeft)
	row := assets.EnemyRow(anim, face)
	n := art.Sheet.Frames(row)

	var col int
	if anim == assets.AnimDeath {
		col = min(age*n/deathDuration, n-1) // bir kez oynar, son karede kalır
	} else {
		col = (age / animFrameTicks) % n // döngü
	}
	drawSprite(screen, art.Sheet.Frame(row, col), pos, 0, 1, flip, 1)
}

// facing, hareket yönüne göre sayfa satırını ve yatay çevirmeyi seçer.
func facing(dir geom.Vec, sideFacesLeft bool) (face int, flipX bool) {
	if math.Abs(dir.X) > math.Abs(dir.Y) {
		movingLeft := dir.X < 0
		return assets.FaceSide, movingLeft != sideFacesLeft
	}
	if dir.Y < 0 {
		return assets.FaceUp, false
	}
	return assets.FaceDown, false
}

func drawHPBar(screen *ebiten.Image, e *Enemy) {
	const w, h = 32, 4
	x, y := float32(e.Pos.X)-w/2, float32(e.Pos.Y)-30
	vector.FillRect(screen, x-1, y-1, w+2, h+2, colHPBorder, false)
	vector.FillRect(screen, x, y, w, h, colHPBack, false)
	vector.FillRect(screen, x, y, w*float32(e.HP/e.MaxHP), h, colHP, false)
}

func (g *Game) drawProjectile(screen *ebiten.Image, p *Projectile) {
	sheet := g.towerArt(p.Kind).Projectile
	frame := sheet.Frame(0, (p.Age/animFrameTicks)%sheet.Frames(0))
	angle := 0.0
	if p.Kind == TowerArrow {
		angle = p.Angle + math.Pi/2 // ok sprite'ı yukarı bakıyor
	}
	drawSprite(screen, frame, p.Pos, angle, 1, false, 1)
}

func (g *Game) drawEffect(screen *ebiten.Image, fx *Effect) {
	sheet := g.towerArt(fx.Kind).Impact
	n := sheet.Frames(0)
	col := min(fx.Age*n/impactDuration, n-1)
	// Alan hasarında patlama, hasar alanı kadar büyük görünsün.
	scale := 1.0
	if fx.Radius > 0 {
		scale = max(1, math.Round(fx.Radius*2/float64(sheet.FrameW)))
	}
	drawSprite(screen, sheet.Frame(0, col), fx.Pos, 0, scale, false, 1)
}

// drawSprite, görüntüyü merkezi pos'a gelecek şekilde döndürüp
// ölçekleyerek çizer. Dönüşüm sırası önemli: önce merkezi orijine
// taşı, sonra çevir/ölçekle/döndür, en son yerine taşı.
func drawSprite(dst, img *ebiten.Image, pos geom.Vec, angle, scale float64, flipX bool, alpha float32) {
	b := img.Bounds()
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-float64(b.Dx())/2, -float64(b.Dy())/2)
	if flipX {
		op.GeoM.Scale(-1, 1)
	}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Rotate(angle)
	op.GeoM.Translate(pos.X, pos.Y)
	op.ColorScale.ScaleAlpha(alpha)
	dst.DrawImage(img, op)
}
