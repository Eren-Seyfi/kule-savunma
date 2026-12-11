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

// Dünya üzerindeki işaretlerin renkleri.
var (
	colOverlay  = color.RGBA{0, 0, 0, 150}
	colOK       = color.RGBA{255, 255, 255, 50}
	colBad      = color.RGBA{255, 60, 60, 70}
	colRange    = color.RGBA{255, 255, 255, 110}
	colSelect   = color.RGBA{255, 220, 120, 220}
	colHPBorder = color.RGBA{20, 10, 10, 255}
	colHPBack   = color.RGBA{90, 20, 20, 255}
	colHP       = color.RGBA{80, 230, 80, 255}
	colShadow   = color.RGBA{0, 0, 0, 70}
	colPathEdge = color.RGBA{189, 106, 98, 255} // karo setindeki yol kenarı
)

// animFrameTicks: döngüsel animasyonlarda (yürüme, mermi) bir karenin
// ekranda kaldığı tick sayısı. 6 tick = saniyede 10 kare.
const animFrameTicks = 6

// Yol şeridinin ölçüleri (piksel). Köşe yarıçapı karo setindeki halka
// parçasının kavisine yakın seçildi.
const (
	pathWidth      = 56
	pathEdgeWidth  = 4
	pathCornerRadi = 48
)

// Karo setinde kullanılan karoların (sütun, satır) konumu, 64'lük ızgarada.
var (
	tileGrass   = [2]int{2, 1}
	tilePathFil = [2]int{9, 2} // "I" parçasının ortası: köşelerine kenar taşmayan yol dokusu

	decorTiles = map[DecorKind][][2]int{
		DecorTree:       {{13, 6}, {14, 6}, {13, 7}, {14, 7}},
		DecorAutumnTree: {{13, 9}, {14, 9}, {13, 10}, {14, 10}},
		DecorRock:       {{13, 12}, {14, 12}, {13, 13}, {14, 13}},
		DecorTuft:       {{11, 9}, {12, 9}},
	}
)

// Draw, ekranı çizer. Durumu değiştirmez; sadece okur.
func (g *Game) Draw(screen *ebiten.Image) {
	if g.art == nil {
		return // görselsiz oyun (testler) çizilemez
	}
	screen.DrawImage(g.mapLayer(), nil)
	g.drawTileMarkers(screen)

	for _, c := range g.corpses {
		g.drawCorpse(screen, c)
	}
	for _, e := range g.enemies {
		if e.Flying() {
			g.drawShadow(screen, e.Pos)
		}
	}
	g.drawSorted(screen)
	// Uçanlar havada: kulelerin ve yerdekilerin üstünde çizilir.
	for _, e := range g.enemies {
		if e.Flying() {
			g.drawEnemy(screen, e)
		}
	}
	for _, p := range g.projectiles {
		g.drawProjectile(screen, p)
	}
	for _, fx := range g.effects {
		g.drawEffect(screen, fx)
	}
	g.drawRanges(screen)

	g.drawUI(screen)
}

// drawSorted, kuleleri ve yerdeki düşmanları yukarıdan aşağıya (Y'ye
// göre) sıralayıp çizer. Kule kaidesi bir üst karoya taştığı için arkadan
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
		if !e.Flying() {
			items = append(items, item{e.Pos.Y, func() { g.drawEnemy(screen, e) }})
		}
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

// --- Harita ------------------------------------------------------------

// mapLayer, değişmeyen haritayı (çim, yol, süslemeler) ilk çağrıda bir
// kez çizer ve saklar. Sonraki karelerde tek DrawImage yeter.
func (g *Game) mapLayer() *ebiten.Image {
	if g.mapImage == nil {
		g.mapImage = g.renderMap(g.level, g.mapDef().Theme)
	}
	return g.mapImage
}

// mapPreview, i. haritanın seçim ekranındaki küçük resmi. Gerçek harita
// çizilip küçültülür; böylece önizleme haritayla hep birebir aynıdır.
func (g *Game) mapPreview(i int) *ebiten.Image {
	if g.previews == nil {
		g.previews = make([]*ebiten.Image, len(maps))
	}
	if g.previews[i] == nil {
		full := g.renderMap(maps[i].Level(), maps[i].Theme)
		defer full.Deallocate()
		img := ebiten.NewImage(GridW*previewTile, GridH*previewTile)
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Scale(previewTile/float64(TileSize), previewTile/float64(TileSize))
		img.DrawImage(full, op)
		g.previews[i] = img
	}
	return g.previews[i]
}

// renderMap, haritanın değişmeyen katmanını (çim, yol, süsler) çizer.
func (g *Game) renderMap(l *Level, th Theme) *ebiten.Image {
	img := ebiten.NewImage(GridW*TileSize, GridH*TileSize)

	// Çim: temanın rengiyle boyanır (sonbahar sarı, kayalık kuru...).
	ground := ebiten.NewImage(img.Bounds().Dx(), img.Bounds().Dy())
	defer ground.Deallocate()
	fillTiled(ground, g.art.Tiles.Frame(tileGrass[1], tileGrass[0]))
	op := &ebiten.DrawImageOptions{}
	op.ColorScale.Scale(th.Ground[0], th.Ground[1], th.Ground[2], 1)
	img.DrawImage(ground, op)

	g.drawPath(img, l.Waypoints)
	for _, d := range l.Decor {
		t := decorTiles[d.Kind][d.Variant%len(decorTiles[d.Kind])]
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(d.TX*TileSize), float64(d.TY*TileSize))
		img.DrawImage(g.art.Tiles.Frame(t[1], t[0]), op)
	}
	return img
}

// drawPath, yolu karo karo dizmek yerine tek parça çizer: yol
// noktalarından yuvarlak köşeli bir şerit oluşturur, önce kenar rengiyle
// biraz geniş, sonra yol dokusuyla doldurulmuş olarak. Böylece karo
// ek yerlerinde çentik oluşmaz.
func (g *Game) drawPath(dst *ebiten.Image, wps []geom.Vec) {
	var path vector.Path
	path.MoveTo(float32(wps[0].X), float32(wps[0].Y))
	for i := 1; i+1 < len(wps); i++ {
		path.ArcTo(float32(wps[i].X), float32(wps[i].Y), float32(wps[i+1].X), float32(wps[i+1].Y), pathCornerRadi)
	}
	last := wps[len(wps)-1]
	path.LineTo(float32(last.X), float32(last.Y))

	stroke := func(img *ebiten.Image, width float32, clr color.Color) {
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(clr)
		vector.StrokePath(img, &path, &vector.StrokeOptions{Width: width, LineJoin: vector.LineJoinRound}, op)
	}

	// 1) Kenar: biraz daha geniş, düz renk.
	stroke(dst, pathWidth+2*pathEdgeWidth, colPathEdge)

	// 2) Doku: yol dokusunu tüm alana döşe, sonra şerit maskesiyle kes.
	b := dst.Bounds()
	tex := ebiten.NewImage(b.Dx(), b.Dy())
	defer tex.Deallocate()
	fillTiled(tex, g.art.Tiles.Frame(tilePathFil[1], tilePathFil[0]))
	mask := ebiten.NewImage(b.Dx(), b.Dy())
	defer mask.Deallocate()
	stroke(mask, pathWidth, color.White)
	// DestinationIn: hedefi (doku) sadece kaynağın (maske) dolu olduğu
	// yerlerde bırakır.
	tex.DrawImage(mask, &ebiten.DrawImageOptions{Blend: ebiten.BlendDestinationIn})
	dst.DrawImage(tex, nil)
}

// fillTiled, görüntüyü bir karoyla baştan sona döşer.
func fillTiled(dst, tile *ebiten.Image) {
	b, tb := dst.Bounds(), tile.Bounds()
	for x := 0; x < b.Dx(); x += tb.Dx() {
		for y := 0; y < b.Dy(); y += tb.Dy() {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(float64(x), float64(y))
			dst.DrawImage(tile, op)
		}
	}
}

// --- Seçim ve imleç ------------------------------------------------------

func (g *Game) hoverOnMap() bool {
	return g.screen == screenPlaying && inBounds(g.hoverTX, g.hoverTY)
}

// ghostTower, kurma modunda imlecin altındaki uygun kareye yarı saydam
// kule önizlemesi.
func (g *Game) ghostTower() *Tower {
	if !g.building || !g.hoverOnMap() || !g.canBuild(g.hoverTX, g.hoverTY) {
		return nil
	}
	return NewTower(g.buildKind, g.hoverTX, g.hoverTY)
}

// drawTileMarkers, imlecin ve seçili kulenin karosunu işaretler.
func (g *Game) drawTileMarkers(screen *ebiten.Image) {
	if t := g.selected; t != nil {
		vector.StrokeRect(screen, float32(t.TX*TileSize)+1, float32(t.TY*TileSize)+1,
			TileSize-2, TileSize-2, 2, colSelect, false)
	}
	if !g.hoverOnMap() {
		return
	}
	x, y := float32(g.hoverTX*TileSize), float32(g.hoverTY*TileSize)
	switch {
	case g.building:
		c := colBad
		if g.canBuild(g.hoverTX, g.hoverTY) {
			c = colOK
		}
		vector.FillRect(screen, x, y, TileSize, TileSize, c, false)
	case g.towerAt(g.hoverTX, g.hoverTY) != nil:
		vector.StrokeRect(screen, x+1, y+1, TileSize-2, TileSize-2, 2, colRange, false)
	}
}

// drawRanges, kurulacak ya da seçili kulenin menzil halkası.
func (g *Game) drawRanges(screen *ebiten.Image) {
	circle := func(c geom.Vec, r float64, clr color.Color) {
		vector.StrokeCircle(screen, float32(c.X), float32(c.Y), float32(r), 2, clr, true)
	}
	if ghost := g.ghostTower(); ghost != nil {
		circle(ghost.Pos, ghost.Stats().Range, colRange)
	}
	if t := g.selected; t != nil {
		circle(t.Pos, t.Stats().Range, colSelect)
	}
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
	case EnemyVoidButterfly:
		return &g.art.VoidButterfly
	case EnemyFirewasp:
		return &g.art.Firewasp
	case EnemyLocust:
		return &g.art.Locust
	case EnemyClampbeetle:
		return &g.art.Clampbeetle
	default:
		return &g.art.Leafbug
	}
}

func (g *Game) drawTower(screen *ebiten.Image, t *Tower, alpha float32) {
	art := g.towerArt(t.Kind)

	// Kaide: alt kenarı karonun alt kenarına hizalı, yukarı taşar.
	// Sayfadaki sütun = seviye (I, II, III).
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(t.TX*TileSize), float64((t.TY+1)*TileSize-art.Base.FrameH))
	op.ColorScale.ScaleAlpha(alpha)
	screen.DrawImage(art.Base.Frame(0, t.Level), op)

	// Silah: atıştan sonra animasyon bir kez oynar, sonra 0. karede bekler.
	weapon := art.Weapons[t.Level]
	n := weapon.Frames(0)
	frame := 0
	if t.FireAge < fireAnimTicks {
		frame = t.FireAge * n / fireAnimTicks
	}
	// Sprite yukarı bakıyor; açı 0 sağı gösterdiği için +90° döndürüyoruz.
	drawSprite(screen, weapon.Frame(0, frame), t.WeaponPos(), t.Angle+math.Pi/2, 1, false, alpha)
}

func (g *Game) drawEnemy(screen *ebiten.Image, e *Enemy) {
	art := g.enemyArt(e.Kind)
	face, flip := facing(e.Dir, art.SideFacesLeft)
	row := assets.EnemyRow(art.MoveAnim, face)
	col := (e.Age / animFrameTicks) % art.Sheet.Frames(row) // döngü
	drawSprite(screen, art.Sheet.Frame(row, col), e.HitPos(), 0, 1, flip, 1)
	drawHPBar(screen, e)
}

// drawCorpse, ölüm animasyonunu bir kez oynatır; uçanlar bu sürede
// yere düşer.
func (g *Game) drawCorpse(screen *ebiten.Image, c *Corpse) {
	art := g.enemyArt(c.Kind)
	face, flip := facing(c.Dir, art.SideFacesLeft)
	row := assets.EnemyRow(assets.AnimDeath, face)
	n := art.Sheet.Frames(row)
	col := min(c.Age*n/deathDuration, n-1) // son karede kalır

	pos := c.Pos
	if c.Kind.Spec().Flying {
		fall := 1 - float64(c.Age)/deathDuration
		pos.Y -= flyHeight * fall
		g.drawShadow(screen, c.Pos)
	}
	drawSprite(screen, art.Sheet.Frame(row, col), pos, 0, 1, flip, 1)
}

// drawShadow, uçan düşmanın yerdeki yassı gölgesi.
func (g *Game) drawShadow(screen *ebiten.Image, pos geom.Vec) {
	if g.shadowImage == nil {
		const d = 32
		g.shadowImage = ebiten.NewImage(d, d)
		vector.FillCircle(g.shadowImage, d/2, d/2, d/2, colShadow, true)
	}
	// Yuvarlağı dikeyde ezip elips yapıyoruz.
	b := g.shadowImage.Bounds()
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-float64(b.Dx())/2, -float64(b.Dy())/2)
	op.GeoM.Scale(1, 0.35)
	op.GeoM.Translate(pos.X, pos.Y+8)
	screen.DrawImage(g.shadowImage, op)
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
	hp := e.HitPos()
	x, y := float32(hp.X)-w/2, float32(hp.Y)-30
	vector.FillRect(screen, x-1, y-1, w+2, h+2, colHPBorder, false)
	vector.FillRect(screen, x, y, w, h, colHPBack, false)
	vector.FillRect(screen, x, y, w*float32(e.HP/e.MaxHP), h, colHP, false)
}

func (g *Game) drawProjectile(screen *ebiten.Image, p *Projectile) {
	sheet := g.towerArt(p.Kind).Projectiles[p.Level]
	frame := sheet.Frame(0, (p.Age/animFrameTicks)%sheet.Frames(0))
	angle := 0.0
	if p.Kind == TowerArrow {
		angle = p.Angle + math.Pi/2 // ok sprite'ı yukarı bakıyor
	}
	drawSprite(screen, frame, p.Pos, angle, 1, false, 1)
}

func (g *Game) drawEffect(screen *ebiten.Image, fx *Effect) {
	sheet := g.towerArt(fx.Kind).Impacts[fx.Level]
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
