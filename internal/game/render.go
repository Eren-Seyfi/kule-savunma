package game

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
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
	colHPSlow   = color.RGBA{110, 200, 255, 255}
	colHPPoison = color.RGBA{150, 230, 60, 255}
	colWork     = color.RGBA{255, 210, 90, 255} // inşaat ilerleme çubuğu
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
	// Sarsıntı varsa dünya ara katmana çizilip kaydırılır; arayüz
	// (panel, menüler) yerinde kalır, okunabilir olsun.
	off := g.sys.shakeOff
	if off == (geom.Vec{}) {
		g.drawWorld(screen)
	} else {
		if g.sys.world == nil {
			g.sys.world = ebiten.NewImage(ScreenWidth, hudTop)
		}
		g.sys.world.Clear()
		g.drawWorld(g.sys.world)
		// Kayan katmanın açtığı kenar boşluğunu sarsılmayan harita örter.
		screen.DrawImage(g.mapLayer(), nil)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(math.Round(off.X), math.Round(off.Y))
		screen.DrawImage(g.sys.world, op)
	}
	g.drawUI(screen)
}

// drawWorld, haritayı ve üstündeki her şeyi (kuleler, düşmanlar,
// mermiler, efektler) çizer.
func (g *Game) drawWorld(screen *ebiten.Image) {
	screen.DrawImage(g.mapLayer(), nil)
	if g.def.Theme.Dungeon {
		g.drawDungeonAnim(screen, g.level)
	}
	g.drawTileMarkers(screen)

	for _, c := range g.corpses {
		g.drawCorpse(screen, c)
	}
	for _, l := range g.loot {
		g.drawLoot(screen, l)
	}
	for _, e := range g.enemies {
		if e.Flying() {
			g.drawShadow(screen, e.Pos, enemyScale(e.Kind))
		}
	}
	// Şok dalgası ve iyileştirme halkası yerde yayılır: kulelerin ve
	// düşmanların altında kalır.
	for _, fx := range g.effects {
		if fx.onGround() {
			g.drawEffect(screen, fx)
		}
	}
	g.drawSorted(screen)
	for _, t := range g.towers {
		drawTowerLife(screen, t)
	}
	// Uçanlar havada: kulelerin ve yerdekilerin üstünde çizilir.
	for _, e := range g.enemies {
		if e.Flying() {
			g.drawEnemy(screen, e)
		}
	}
	for _, p := range g.projectiles {
		g.drawProjectile(screen, p)
	}
	g.drawRocks(screen)
	for _, fx := range g.effects {
		if !fx.onGround() {
			g.drawEffect(screen, fx)
		}
	}
	g.drawWeather(screen) // menzil halkaları ve kapı yazıları sisin üstünde kalsın
	g.drawRanges(screen)
	g.drawGateLabels(screen)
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
	for _, u := range g.units {
		items = append(items, item{u.Pos.Y, func() { g.drawUnit(screen, u) }})
	}
	if g.hero != nil {
		g.drawHeroOrder(screen)
		items = append(items, item{g.hero.Pos.Y, func() { g.drawHero(screen) }})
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

	// Çim: temanın rengiyle boyanır (sonbahar sarı, buzul karlı...).
	g.drawGround(img, th)

	g.drawPath(img, l.Routes, th)
	drawGateArrows(img, l)
	if th.Dungeon {
		g.drawDungeonDecor(img, l)
		return img
	}
	for _, d := range l.Decor {
		t := decorTiles[d.Kind][d.Variant%len(decorTiles[d.Kind])]
		// İki ağaç karosunun sol sütunu, karo setindeki komşu çimden kalma
		// boydan boya yeşil bir çizgi. Yeşil zeminde görünmez, kar ya da
		// toprakta görünür; o yüzden süslerin sol sütunu çizilmez (diğer
		// süslerde o sütun zaten boş).
		frame := g.art.Tiles.Frame(t[1], t[0])
		b := frame.Bounds()
		frame = frame.SubImage(image.Rect(b.Min.X+1, b.Min.Y, b.Max.X, b.Max.Y)).(*ebiten.Image)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(d.TX*TileSize+1), float64(d.TY*TileSize))
		img.DrawImage(frame, op)
	}
	return img
}

// drawPath, yolu karo karo dizmek yerine tek parça çizer: yol
// noktalarından yuvarlak köşeli bir şerit oluşturur, önce kenar rengiyle
// biraz geniş, sonra yol dokusuyla doldurulmuş olarak. Böylece karo
// ek yerlerinde çentik oluşmaz.
func (g *Game) drawPath(dst *ebiten.Image, routes []Route, th Theme) {
	// Bütün rotalar tek yolun alt yolları: kenar hepsine birden, doku da
	// hepsine birden çizilir. Böylece kavşakta bir rotanın kenar çizgisi
	// diğerinin dokusunun üstünde kalmaz.
	var path vector.Path
	for _, r := range routes {
		wps := r.Waypoints
		path.MoveTo(float32(wps[0].X), float32(wps[0].Y))
		for i := 1; i+1 < len(wps); i++ {
			path.ArcTo(float32(wps[i].X), float32(wps[i].Y), float32(wps[i+1].X), float32(wps[i+1].Y), pathCornerRadi)
		}
		last := wps[len(wps)-1]
		path.LineTo(float32(last.X), float32(last.Y))
	}

	stroke := func(img *ebiten.Image, width float32, clr color.Color) {
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(clr)
		vector.StrokePath(img, &path, &vector.StrokeOptions{Width: width, LineJoin: vector.LineJoinRound}, op)
	}

	// 1) Kenar: biraz daha geniş, düz renk.
	edge, tile := color.Color(colPathEdge), g.art.Tiles.Frame(tilePathFil[1], tilePathFil[0])
	if th.Dungeon {
		edge, tile = colDungeonEdge, g.art.DungeonPath
	}
	stroke(dst, pathWidth+2*pathEdgeWidth, edge)

	// 2) Doku: yol dokusunu tüm alana döşe, sonra şerit maskesiyle kes.
	b := dst.Bounds()
	tex := ebiten.NewImage(b.Dx(), b.Dy())
	defer tex.Deallocate()
	fillTiled(tex, tile)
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

// ghostTower, kurma menüsünde üstüne gelinen kulenin, menünün açıldığı
// karoda yarı saydam önizlemesi. Kilitli kule önizlenmez: kurulamaz.
func (g *Game) ghostTower() *Tower {
	kind, ok := g.hoveredBuildKind()
	if !ok || !g.canUseTower(kind) {
		return nil
	}
	return NewTower(kind, g.menuTX, g.menuTY)
}

// drawTileMarkers, imlecin ve seçili kulenin karosunu işaretler.
func (g *Game) drawTileMarkers(screen *ebiten.Image) {
	if t := g.selected; t != nil {
		vector.StrokeRect(screen, float32(t.TX*TileSize)+1, float32(t.TY*TileSize)+1,
			TileSize-2, TileSize-2, 2, colSelect, false)
	}
	if g.menuOpen {
		vector.FillRect(screen, float32(g.menuTX*TileSize), float32(g.menuTY*TileSize), TileSize, TileSize, colOK, false)
	}
	if !g.hoverOnMap() || g.overBuildMenu() {
		return
	}
	x, y := float32(g.hoverTX*TileSize), float32(g.hoverTY*TileSize)
	if g.towerAt(g.hoverTX, g.hoverTY) != nil || g.canBuild(g.hoverTX, g.hoverTY) {
		// Tıklanabilir karo: kule (seç) ya da boş yer (kurma menüsü).
		vector.StrokeRect(screen, x+1, y+1, TileSize-2, TileSize-2, 2, colRange, false)
	}
}

// drawRanges, kurulacak ya da seçili kulenin menzil halkası.
func (g *Game) drawRanges(screen *ebiten.Image) {
	circle := func(t *Tower, clr color.Color) {
		c, r := t.Pos, t.Stats().Range
		if r <= 0 {
			return
		}
		if t.Kind.Spec().Attack == attackUnits {
			// Kışlanın halkası askerlerin toplandığı yolun üstünde.
			var ok bool
			if c, ok = g.rallyPoint(t.TX, t.TY); !ok {
				clr = colWarn // buraya kurulamaz: yol çok uzak
				c = t.Pos
			}
			vector.FillCircle(screen, float32(c.X), float32(c.Y), 4, clr, true)
		}
		vector.StrokeCircle(screen, float32(c.X), float32(c.Y), float32(r), 2, clr, true)
	}
	if ghost := g.ghostTower(); ghost != nil {
		circle(ghost, colRange)
	}
	if t := g.selected; t != nil {
		circle(t, colSelect)
	}
}

// --- Varlıklar ---------------------------------------------------------

// towerArt / enemyArt: oyun türlerini görsellere bağlayan tek yer.
// Kulenin görünüşü (Look) olan set döner; yeni kuleler bir seti boyar.
func (g *Game) towerArt(k TowerKind) *assets.Tower {
	switch k.Spec().Look {
	case TowerCannon:
		return &g.art.Cannon
	case TowerTesla:
		return &g.art.Tesla
	case TowerMage:
		return &g.art.Mage
	case TowerMissile:
		return &g.art.Missile
	case TowerShock:
		return &g.art.Shock
	case TowerPoison:
		return &g.art.Poison
	case TowerBallista:
		return &g.art.Ballista
	default:
		return &g.art.Arrow
	}
}

// towerTint, kule türünün renk tonu; alpha ile saydamlaştırılır.
func towerTint(k TowerKind, alpha float32) ebiten.ColorScale {
	var cs ebiten.ColorScale
	if t := k.Spec().Tint; t != [3]float32{} {
		cs.Scale(t[0], t[1], t[2], 1)
	}
	cs.ScaleAlpha(alpha)
	return cs
}

// enemyArt, türün görünüşü (Look) olan görsel setini döndürür; varyantlar
// aynı görseli renk ve boyla ayırt edilir.
func (g *Game) enemyArt(k EnemyKind) *assets.Enemy {
	switch k.Spec().Look {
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
	case EnemyOrc:
		return &g.art.Orc
	case EnemySlime:
		return &g.art.Slime
	case EnemyDemon:
		return &g.art.Demon
	case EnemyBloodMonster:
		return &g.art.BloodMonster
	default:
		return &g.art.Leafbug
	}
}

func (g *Game) drawTower(screen *ebiten.Image, t *Tower, alpha float32) {
	if t.Busy() {
		g.drawConstruction(screen, t)
		return
	}
	art := g.towerArt(t.Kind)

	// Kaide: alt kenarı karonun alt kenarına hizalı, yukarı taşar.
	// Sayfadaki sütun = seviye (I, II, III).
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(t.TX*TileSize), float64((t.TY+1)*TileSize-art.Base.FrameH))
	op.ColorScale = towerTint(t.Kind, alpha)
	if t.Stunned() {
		op.ColorScale.Scale(0.8, 0.6, 1.2, 1) // lanetli: mora çalar
	}
	screen.DrawImage(art.Base.Frame(0, t.Level), op)

	if t.Kind.Spec().Attack == attackUnits {
		// Kışlanın silahı yok: tepesinde bir nöbetçi durur.
		sheet := g.unitSheet(t.Level)
		frame := sheet.Frame(assets.UnitIdle, (t.Age/animFrameTicks)%sheet.Frames(assets.UnitIdle))
		drawSpriteCS(screen, frame, t.WeaponPos(), 0, 1, false, towerAlpha(alpha))
		return
	}
	weapon := art.Weapons[t.Level]
	row, frame := weaponFrame(t, weapon)
	// Sprite yukarı bakıyor; açı 0 sağı gösterdiği için +90° döndürüyoruz.
	angle := 0.0
	if t.Kind.Spec().AimsWeapon {
		angle = t.Angle + math.Pi/2
	}
	cs := towerTint(t.Kind, alpha)
	if t.Stunned() {
		cs.Scale(0.8, 0.6, 1.2, 1)
	}
	drawSpriteCS(screen, weapon.Frame(row, frame), t.WeaponPos(), angle, 1, false, cs)
}

// weaponFrame, silahın o anki karesi. Paketteki silahlar üç türlü:
//   - iki satırlı (kristal, rün): 0. satır bekleme döngüsü, ateşte 1. satır;
//   - tek satırlı ve dönmeyen (şok piramidi): sürekli döngü;
//   - tek satırlı ve dönen (ok, mancınık, füze): atıştan sonra bir kez oynar.
func weaponFrame(t *Tower, w *assets.Sheet) (row, col int) {
	firing := t.FireAge < fireAnimTicks
	switch {
	case w.Rows() >= 2 && firing:
		return 1, t.FireAge * w.Frames(1) / fireAnimTicks
	case w.Rows() >= 2, !t.Kind.Spec().AimsWeapon:
		return 0, (t.Age / animFrameTicks) % w.Frames(0)
	case firing:
		return 0, t.FireAge * w.Frames(0) / fireAnimTicks
	}
	return 0, 0
}

func (g *Game) drawEnemy(screen *ebiten.Image, e *Enemy) {
	if e.Kind.Spec().Chapter {
		drawBossAura(screen, e)
	}
	art := g.enemyArt(e.Kind)
	face, flip := facing(e.Dir, art.SideFacesLeft)
	row := assets.EnemyRow(art.MoveAnim, face)
	col := (e.Age / animFrameTicks) % art.Sheet.Frames(row) // döngü
	cs := enemyTint(e.Kind)
	if e.Slowed() {
		cs.Scale(0.75, 0.9, 1.2, 1) // yavaşlatılmış: buz mavisine çalar
	}
	if e.Poisoned() {
		cs.Scale(0.8, 1.15, 0.7, 1) // zehirli: yeşile çalar
	}
	if e.Enraged() {
		// Öfkeli: kızıl, nabız gibi atan bir ton.
		pulse := float32(0.15 * (1 + math.Sin(float64(e.Age)*0.4)))
		cs.Scale(1.2+pulse, 0.7, 0.6, 1)
	}
	if e.Phased() {
		cs.ScaleAlpha(0.25) // görünmez hayalet: silik bir gölge
	}
	frame := art.Sheet.Frame(row, col)
	if e.Frozen() {
		// Donmuş: renk çarpmak koyulaştırır (kırmızı boss mora döner);
		// renk matrisi ise renkleri soldurup üstüne buz mavisi ekler.
		var cm colorm.ColorM
		cm.Scale(0.45, 0.55, 0.65, 1)
		cm.Translate(0.35, 0.55, 0.75, 0)
		geo := spriteGeoM(frame, e.HitPos(), 0, enemyScale(e.Kind), flip)
		colorm.DrawImage(screen, frame, cm, &colorm.DrawImageOptions{GeoM: geo})
	} else {
		drawSpriteCS(screen, frame, e.HitPos(), 0, enemyScale(e.Kind), flip, cs)
	}
	if e.Shield() > 0 {
		drawShield(screen, e)
	}
	if !e.Kind.Spec().Chapter { // bölüm sonu bossunun çubuğu ekranın altında
		drawHPBar(screen, e)
	}
}

// drawBossAura, bölüm sonu bossunun altında nabız gibi atan bir parıltı
// ve çevresinde dönen kıvılcımlar. Boss bu sayede uzaktan, sıradan
// düşmanlarla karışmadan seçilir.
func drawBossAura(dst *ebiten.Image, e *Enemy) {
	a := e.Kind.Spec().Aura
	c := e.HitPos()
	cx, cy := float32(c.X), float32(c.Y)
	t := float64(e.Age)
	pulse := float32(0.5 + 0.5*math.Sin(t*0.12))
	r := float32(20*enemyScale(e.Kind)) * (1 + 0.08*pulse)
	alpha := 1.0
	if e.Phased() {
		alpha = 0.3 // görünmezken parıltı da söner
	}
	glow := func(rad float32, al float64) {
		vector.FillCircle(dst, cx, cy, rad, color.NRGBA{a[0], a[1], a[2], uint8(al * alpha)}, true)
	}
	// İç içe saydam halkalar yumuşak bir ışık gibi görünür.
	glow(r*1.25, 18)
	glow(r, 26+20*float64(pulse))
	glow(r*0.7, 30)
	vector.StrokeCircle(dst, cx, cy, r*1.1, 2, color.NRGBA{a[0], a[1], a[2], uint8(150 * alpha)}, true)

	const embers = 6
	for i := range embers {
		ang := t*0.045 + float64(i)*2*math.Pi/embers
		ex := cx + r*1.1*float32(math.Cos(ang))
		ey := cy + r*1.1*float32(math.Sin(ang))*0.55 // yassı yörünge: derinlik hissi
		vector.FillCircle(dst, ex, ey, 3.5, color.NRGBA{255, 245, 210, uint8(220 * alpha)}, true)
		vector.FillCircle(dst, ex, ey, 7, color.NRGBA{a[0], a[1], a[2], uint8(90 * alpha)}, true)
	}
}

// chapterBoss, sahadaki ilk bölüm sonu bossu (yoksa nil).
func (g *Game) chapterBoss() *Enemy {
	for _, e := range g.enemies {
		if e.Active() && e.Kind.Spec().Chapter {
			return e
		}
	}
	return nil
}

// Bölüm sonu bossunun can çubuğu: ekranın altında, panelin hemen üstünde.
const (
	bossBarW   = 560
	bossBarH   = 14
	bossBoxH   = lineH + bossBarH + 20
	bossBoxGap = 8 // kutu ile alt panel arası
)

func bossBarBox() image.Rectangle {
	x := (ScreenWidth - bossBarW) / 2
	y := hudTop - bossBoxGap - bossBoxH
	return image.Rect(x-12, y, x+bossBarW+12, y+bossBoxH)
}

// drawBossBar, bölüm sonu bossunun adını ve büyük can çubuğunu çizer.
func (g *Game) drawBossBar(dst *ebiten.Image) {
	e := g.chapterBoss()
	if e == nil {
		return
	}
	spec := e.Kind.Spec()
	a := spec.Aura
	box := bossBarBox()
	bx, by := float32(box.Min.X), float32(box.Min.Y)
	vector.FillRect(dst, bx, by, float32(box.Dx()), float32(box.Dy()), color.NRGBA{0, 0, 0, 170}, false)
	vector.StrokeRect(dst, bx, by, float32(box.Dx()), float32(box.Dy()), 2, color.NRGBA{a[0], a[1], a[2], 200}, false)

	x, y := float32(box.Min.X+12), by+6+lineH+4
	ty := float64(by) + 6
	name := spec.Name
	if s := e.Shield(); s > 0 {
		name += fmt.Sprintf(T("  [kalkan %d]"), s)
	}
	drawText(dst, name, float64(x), ty, textBody, colWarn, text.AlignStart)
	drawText(dst, fmt.Sprintf("%.0f", math.Ceil(e.HP)), float64(x+bossBarW), ty, textBody, colText, text.AlignEnd)

	vector.FillRect(dst, x-1, y-1, bossBarW+2, bossBarH+2, colHPBorder, false)
	vector.FillRect(dst, x, y, bossBarW, bossBarH, colHPBack, false)
	fill := color.Color(color.NRGBA{a[0], a[1], a[2], 255})
	if e.Enraged() {
		fill = colWarn // öfkelenince çubuk kızarır
	}
	vector.FillRect(dst, x, y, bossBarW*float32(e.HP/e.MaxHP), bossBarH, fill, false)
}

// drawShield, kalkanlı düşmanın çevresinde mavi bir kabarcık; kalan her
// kalkan için kabarcığın üstünde bir nokta.
func drawShield(dst *ebiten.Image, e *Enemy) {
	c := e.HitPos()
	r := float32(22 * enemyScale(e.Kind))
	cx, cy := float32(c.X), float32(c.Y)
	vector.FillCircle(dst, cx, cy, r, color.NRGBA{120, 190, 255, 45}, true)
	vector.StrokeCircle(dst, cx, cy, r, 2, color.NRGBA{150, 210, 255, 180}, true)
	n := e.Shield()
	for i := range n {
		x := cx + (float32(i)-float32(n-1)/2)*8 // noktalar ortalanır
		vector.FillCircle(dst, x, cy+r-2, 3, color.NRGBA{200, 235, 255, 230}, true)
	}
}

// enemyTint, türün renk tonu (varyantları ayırt etmek için).
func enemyTint(k EnemyKind) ebiten.ColorScale {
	var cs ebiten.ColorScale
	if t := k.Spec().Tint; t != [3]float32{} {
		cs.Scale(t[0], t[1], t[2], 1)
	}
	return cs
}

// enemyScale, türün çizim boyu (0 = 1).
func enemyScale(k EnemyKind) float64 { return or1(k.Spec().Scale) }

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
		g.drawShadow(screen, c.Pos, enemyScale(c.Kind))
	}
	drawSpriteCS(screen, art.Sheet.Frame(row, col), pos, 0, enemyScale(c.Kind), flip, enemyTint(c.Kind))
}

// drawShadow, uçan düşmanın yerdeki yassı gölgesi.
func (g *Game) drawShadow(screen *ebiten.Image, pos geom.Vec, scale float64) {
	if g.shadowImage == nil {
		const d = 32
		g.shadowImage = ebiten.NewImage(d, d)
		vector.FillCircle(g.shadowImage, d/2, d/2, d/2, colShadow, true)
	}
	// Yuvarlağı dikeyde ezip elips yapıyoruz.
	b := g.shadowImage.Bounds()
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-float64(b.Dx())/2, -float64(b.Dy())/2)
	op.GeoM.Scale(scale, 0.35*scale)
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
	const h = 4
	sc := enemyScale(e.Kind)
	w := float32(32 * max(1, sc)) // büyük düşmanın çubuğu da büyük
	hp := e.HitPos()
	x, y := float32(hp.X)-w/2, float32(hp.Y-30*max(0.7, sc))
	vector.FillRect(screen, x-1, y-1, w+2, h+2, colHPBorder, false)
	vector.FillRect(screen, x, y, w, h, colHPBack, false)
	fill := colHP
	switch {
	case e.Poisoned():
		fill = colHPPoison // zehirlinin can çubuğu zehir yeşili
	case e.Slowed(), e.Frozen():
		fill = colHPSlow // yavaşlatılanın can çubuğu buz mavisi
	}
	vector.FillRect(screen, x, y, w*float32(e.HP/e.MaxHP), h, fill, false)
}

// drawTowerLife, yıpranmış kulenin karosunun altına can çubuğu çizer
// (sapasağlam kulede çizilmez, harita kalabalıklaşmasın).
func drawTowerLife(screen *ebiten.Image, t *Tower) {
	if t.Life() >= 1 {
		return
	}
	const w, h = 40, 4
	x, y := float32(t.Pos.X)-w/2, float32(t.Pos.Y)+TileSize/2-h-4
	vector.FillRect(screen, x-1, y-1, w+2, h+2, colHPBorder, false)
	vector.FillRect(screen, x, y, w, h, colHPBack, false)
	vector.FillRect(screen, x, y, w*float32(t.Life()), h, lifeColor(t.Life()), false)
}

// lifeColor, kule canının rengi: yeşil, sarı, kırmızı.
func lifeColor(life float64) color.Color {
	switch {
	case life > 0.5:
		return colHP
	case life > 0.25:
		return colGold
	}
	return colWarn
}

// lobScale, bombacının bombasının çizim ölçeği: zehir küresinin görseli
// küçük, havadaki bomba seçilebilsin.
const lobScale = 1.8

func (g *Game) drawProjectile(screen *ebiten.Image, p *Projectile) {
	sheet := g.towerArt(p.Kind).Projectiles[p.Level]
	if sheet == nil {
		return
	}
	frame := sheet.Frame(0, (p.Age/animFrameTicks)%sheet.Frames(0))
	angle := 0.0
	if p.Kind.Spec().AimsProjectile {
		angle = p.Angle + math.Pi/2 // ok/füze sprite'ı yukarı bakıyor
	}
	pos, scale := p.Pos, 1.0
	if p.Kind.Spec().Lob {
		scale = lobScale
	}
	if h := p.Height(); h > 0 {
		// Yerdeki gölge bombanın nereye düşeceğini, kayan sprite yayı gösterir.
		vector.FillCircle(screen, float32(p.Pos.X), float32(p.Pos.Y), float32(max(3, 6-h/32)), color.NRGBA{0, 0, 0, 70}, true)
		pos.Y -= h
		angle = float64(p.Age) * 0.15 // havada dönerek gider
	}
	drawSpriteCS(screen, frame, pos, angle, scale, false, towerTint(p.Kind, 1))
}

func (g *Game) drawEffect(screen *ebiten.Image, fx *Effect) {
	switch fx.Style {
	case effectBolt:
		drawBolt(screen, fx)
		return
	case effectPulse:
		g.drawPulse(screen, fx)
		return
	case effectPoof:
		n := g.art.Construction.Frames(constructionPoofRow)
		g.drawConstructionFrame(screen, fx.Pos, constructionPoofRow, min(fx.Age*n/poofTicks, n-1))
		return
	case effectCollapse:
		g.drawCollapse(screen, fx)
		return
	case effectHeal:
		drawHeal(screen, fx)
		return
	case effectFloatText:
		drawFloatText(screen, fx)
		return
	case effectSprite:
		g.drawSpriteFx(screen, fx)
		return
	case effectBlast:
		drawBlast(screen, fx)
		return
	}
	sheet := g.towerArt(fx.Kind).Impacts[fx.Level]
	if sheet == nil {
		return
	}
	n := sheet.Frames(0)
	col := min(fx.Age*n/impactDuration, n-1)
	// Alan hasarında patlama, hasar alanı kadar büyük görünsün.
	scale := 1.0
	if fx.Radius > 0 {
		scale = max(1, math.Round(fx.Radius*2/float64(sheet.FrameW)))
	}
	cs := towerTint(fx.Kind, 1)
	if t := fx.Kind.Spec().ImpactTint; t != [3]float32{} {
		cs = ebiten.ColorScale{}
		cs.Scale(t[0], t[1], t[2], 0.85)
	}
	drawSpriteCS(screen, sheet.Frame(0, col), fx.Pos, 0, scale, false, cs)
}

// drawSprite, görüntüyü merkezi pos'a gelecek şekilde döndürüp
// ölçekleyerek çizer. Dönüşüm sırası önemli: önce merkezi orijine
// taşı, sonra çevir/ölçekle/döndür, en son yerine taşı.
func drawSprite(dst, img *ebiten.Image, pos geom.Vec, angle, scale float64, flipX bool, alpha float32) {
	var cs ebiten.ColorScale
	cs.ScaleAlpha(alpha)
	drawSpriteCS(dst, img, pos, angle, scale, flipX, cs)
}

// drawSpriteCS, drawSprite'ın renk ölçekli hâli (ör. yavaşlayan düşmanı boyamak için).
func drawSpriteCS(dst, img *ebiten.Image, pos geom.Vec, angle, scale float64, flipX bool, cs ebiten.ColorScale) {
	op := &ebiten.DrawImageOptions{GeoM: spriteGeoM(img, pos, angle, scale, flipX)}
	op.ColorScale = cs
	dst.DrawImage(img, op)
}

// spriteGeoM, görüntüyü merkezi pos'a gelecek şekilde yerleştiren dönüşüm.
func spriteGeoM(img *ebiten.Image, pos geom.Vec, angle, scale float64, flipX bool) ebiten.GeoM {
	b := img.Bounds()
	var m ebiten.GeoM
	m.Translate(-float64(b.Dx())/2, -float64(b.Dy())/2)
	if flipX {
		m.Scale(-1, 1)
	}
	m.Scale(scale, scale)
	m.Rotate(angle)
	m.Translate(pos.X, pos.Y)
	return m
}

// Şimşek kristalinin seviye renkleri (kaide ve kristalle uyumlu).
var boltColors = [maxLevel]color.RGBA{
	{150, 230, 255, 255}, // I: buz mavisi
	{255, 175, 80, 255},  // II: turuncu
	{215, 255, 90, 255},  // III: sarı-yeşil
}

// drawBolt, From'dan Pos'a zikzak bir yıldırım çizer: renkli kalın bir
// parıltı ve üstünde beyaz ince bir çekirdek. Zikzak her 2 tickte bir
// değişir, böylece yıldırım titrer; ömrü bitirken solar.
func drawBolt(dst *ebiten.Image, fx *Effect) {
	seg := fx.Pos.Sub(fx.From)
	n := max(2, int(seg.Len()/14))
	normal := geom.Vec{X: -seg.Y, Y: seg.X}.Normalize()
	rng := rand.New(rand.NewPCG(uint64(fx.From.X*131+fx.Pos.Y*7), uint64(fx.Age/2)))

	var path vector.Path
	path.MoveTo(float32(fx.From.X), float32(fx.From.Y))
	for i := 1; i < n; i++ {
		p := fx.From.Add(seg.Scale(float64(i) / float64(n))).Add(normal.Scale((rng.Float64() - 0.5) * 18))
		path.LineTo(float32(p.X), float32(p.Y))
	}
	path.LineTo(float32(fx.Pos.X), float32(fx.Pos.Y))

	fade := 1 - float32(fx.Age)/float32(boltTicks)
	stroke := func(width float32, clr color.RGBA, alpha float32) {
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(clr)
		op.ColorScale.ScaleAlpha(alpha * fade)
		vector.StrokePath(dst, &path, &vector.StrokeOptions{Width: width, LineJoin: vector.LineJoinRound}, op)
	}
	stroke(6, boltColors[fx.Level], 0.55)
	stroke(2, color.RGBA{255, 255, 255, 255}, 1)
}

// drawHeal, şifacının iyileştirme halkası: yeşil, genişleyip solan bir
// daire ve üstünde yükselen artı işareti.
func drawHeal(dst *ebiten.Image, fx *Effect) {
	t := float32(fx.Age) / float32(healFxTicks)
	cx, cy := float32(fx.Pos.X), float32(fx.Pos.Y)
	r := float32(fx.Radius) * min(1, 0.3+t)
	a := uint8(150 * (1 - t))
	vector.FillCircle(dst, cx, cy, r, color.NRGBA{90, 230, 110, a / 4}, true)
	vector.StrokeCircle(dst, cx, cy, r, 2, color.NRGBA{140, 255, 150, a}, true)
	// Artı: düşmanın başının üstünde yükselir.
	py := cy - 36 - 16*t
	vector.FillRect(dst, cx-6, py-2, 12, 4, color.NRGBA{160, 255, 170, a}, false)
	vector.FillRect(dst, cx-2, py-6, 4, 12, color.NRGBA{160, 255, 170, a}, false)
}

// drawFloatText, Pos'tan yükselen ve son yarısında solan altın yazısı.
func drawFloatText(dst *ebiten.Image, fx *Effect) {
	t := float64(fx.Age) / float64(fx.Life)
	a := uint8(255 * min(1, 2*(1-t)))
	y := max(fx.Pos.Y-16-28*t, 2) // en üst sıradaki yazı da görünsün
	drawText(dst, fx.Text, fx.Pos.X+1, y+1, textBody, color.NRGBA{0, 0, 0, a}, text.AlignCenter)
	drawText(dst, fx.Text, fx.Pos.X, y, textBody, color.NRGBA{255, 215, 80, a}, text.AlignCenter)
}

// drawPulse, şok kulesinin dalgası: paketteki genişleyen halka
// animasyonu, kulenin menzili kadar büyütülür; altında solan bir alan.
func (g *Game) drawPulse(dst *ebiten.Image, fx *Effect) {
	t := float32(fx.Age) / float32(pulseTicks)
	cx, cy := float32(fx.Pos.X), float32(fx.Pos.Y)
	vector.FillCircle(dst, cx, cy, float32(fx.Radius)*min(1, t*1.5), color.NRGBA{120, 200, 255, uint8(60 * (1 - t))}, true)

	sheet := g.towerArt(fx.Kind).Projectiles[fx.Level]
	if sheet == nil {
		return
	}
	n := sheet.Frames(0)
	col := min(fx.Age*n/pulseTicks, n-1)
	// Halkanın en büyük karesi, karenin ~%90'ını kaplıyor.
	scale := 2 * fx.Radius / (float64(sheet.FrameW) * 0.9)
	drawSprite(dst, sheet.Frame(0, col), fx.Pos, 0, scale, false, 0.6)
}

// İnşaat sayfasının satırları: 2*seviye = o seviyenin iskelesi (döngü),
// 2*seviye-1 = o iskeleye geçiş tozu, 5 = bitiş tozu.
const constructionPoofRow = 5

// drawConstruction, kurulan ya da yükseltilen kuleyi çizer: iskele,
// yanında büyü yapan inşaatçı ve ilerleme çubuğu. Yükseltmenin başında
// önce geçiş tozu eski kuleyi örter, sonra yeni seviyenin iskelesi görünür.
func (g *Game) drawConstruction(dst *ebiten.Image, t *Tower) {
	sheet := g.art.Construction
	stage := t.Level
	if t.Upgrading() {
		stage++
	}
	elapsed := t.workTotal - t.work
	row := 2 * stage
	col := (elapsed / animFrameTicks) % sheet.Frames(row)
	if t.Upgrading() && elapsed < poofTicks {
		row = 2*stage - 1
		col = elapsed * sheet.Frames(row) / poofTicks
	}
	g.drawConstructionFrame(dst, t.Pos, row, col)

	// İnşaatçı: karonun sol altında, kuleye büyü yapar (3. satır, önden).
	wisp := g.art.Wisp
	wcol := (elapsed / animFrameTicks) % wisp.Frames(3)
	drawSprite(dst, wisp.Frame(3, wcol), t.Pos.Add(geom.Vec{X: -30, Y: 10}), 0, 1, false, 1)

	// İlerleme çubuğu: karonun altında.
	const w, h = 44, 4
	x, y := float32(t.Pos.X)-w/2, float32(t.Pos.Y)+TileSize/2-h-3
	vector.FillRect(dst, x-1, y-1, w+2, h+2, colHPBorder, false)
	vector.FillRect(dst, x, y, w*float32(t.WorkProgress()), h, colWork, false)
}

// drawConstructionFrame, inşaat sayfasından bir kareyi karoya hizalar:
// iskele karede x=64..128 aralığında, tabanı y=192'de durur.
func (g *Game) drawConstructionFrame(dst *ebiten.Image, tileCenter geom.Vec, row, col int) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(tileCenter.X-96, tileCenter.Y+TileSize/2-192)
	dst.DrawImage(g.art.Construction.Frame(row, col), op)
}

// drawCollapse, satılan kulenin yıkılışı: kaide ilk yarıda yere gömülür
// (alttan kırpılarak aşağı kayar), üstünde toz bulutu kalkıp çöker.
func (g *Game) drawCollapse(dst *ebiten.Image, fx *Effect) {
	art := g.towerArt(fx.Kind)
	sink := min(1, float64(fx.Age)/(collapseTicks*0.5))
	if sink < 1 {
		base := art.Base.Frame(0, fx.Level)
		b := base.Bounds()
		drop := int(float64(b.Dy()) * sink)
		visible := base.SubImage(image.Rect(b.Min.X, b.Min.Y, b.Max.X, b.Max.Y-drop)).(*ebiten.Image)
		op := &ebiten.DrawImageOptions{}
		ground := fx.Pos.Y + TileSize/2
		op.GeoM.Translate(fx.Pos.X-TileSize/2, ground-float64(b.Dy())+float64(drop))
		op.ColorScale = towerTint(fx.Kind, float32(1-sink*0.4))
		dst.DrawImage(visible, op)
	}

	dust := g.art.Collapse
	n := dust.Frames(0)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(fx.Pos.X-128, fx.Pos.Y+TileSize/2-156)
	dst.DrawImage(dust.Frame(0, min(fx.Age*n/collapseTicks, n-1)), op)
}

// --- Askerler ve hazır efektler ---------------------------------------------

// unitSheet, kışla seviyesinin askeri: I-II piyade, III şövalye.
func (g *Game) unitSheet(level int) *assets.Sheet {
	if level >= 2 {
		return g.art.Knight
	}
	return g.art.Soldier
}

// towerAlpha, sadece saydamlık (hayalet kule önizlemesi için).
func towerAlpha(alpha float32) ebiten.ColorScale {
	var cs ebiten.ColorScale
	cs.ScaleAlpha(alpha)
	return cs
}

// drawUnit, askeri o anki işine göre (bekleme, yürüme, saldırı, ölüm) çizer.
func (g *Game) drawUnit(screen *ebiten.Image, u *Unit) {
	sheet := g.unitSheet(u.Look())
	var row, col int
	switch {
	case u.Dead():
		if u.deadTicks > corpseTicks {
			return // ceset bir saniye sonra kaybolur
		}
		row = assets.UnitDeath
		n := sheet.Frames(row)
		col = min(u.deadTicks*n/unitDeathTicks, n-1)
	case u.AttackAge < unitAttackTicks:
		row = assets.UnitAttack
		col = u.AttackAge * sheet.Frames(row) / unitAttackTicks
	case u.Moving:
		row = assets.UnitWalk
		col = (u.Age / animFrameTicks) % sheet.Frames(row)
	default:
		row = assets.UnitIdle
		col = (u.Age / animFrameTicks) % sheet.Frames(row)
	}
	drawSpriteCS(screen, sheet.Frame(row, col), u.Pos, 0, 1, u.FaceLeft, ebiten.ColorScale{})
	if u.Dead() || u.HP >= u.MaxHP {
		return
	}
	const w, h = 24, 3
	x, y := float32(u.Pos.X)-w/2, float32(u.Pos.Y)-26
	vector.FillRect(screen, x-1, y-1, w+2, h+2, colHPBorder, false)
	vector.FillRect(screen, x, y, w, h, colHPBack, false)
	vector.FillRect(screen, x, y, w*float32(u.HP/u.MaxHP), h, colUnitHP, false)
}

// colUnitHP, askerin can çubuğu (düşmanlarınkinden ayırt edilsin diye mavi).
var colUnitHP = color.RGBA{90, 170, 255, 255}

// fxArt, hazır efektin görselleri.
func (g *Game) fxArt(id fxID) *assets.FX {
	a := g.art
	return [fxCount]*assets.FX{
		fxLevelUp: &a.LevelUp, fxCoin: &a.Coin, fxRoar: &a.Roar, fxHeal: &a.Heal,
		fxSlime: &a.SlimeSplat, fxHit: &a.HitSpark, fxRespawn: &a.Respawn,
		fxBlood: &a.BloodSplat, fxBoom: &a.Boom, fxPoof: &a.DeathPoof,
		fxBomb: &a.Bomb, fxFreeze: &a.Freeze, fxPotion: &a.Potion, fxHorn: &a.Horn,
		fxSparkle: &a.Sparkle, fxPerk: &a.Perk, fxGem: &a.GemBurst,
	}[id]
}

// drawBlast, mağaza eşyasının düştüğü yerden alanın sınırına kadar
// yayılan halka: hızla genişler (kök eğrisi), giderek söner; içi hafifçe
// boyanır, böylece etkinin nereye kadar ulaştığı görülür.
func drawBlast(dst *ebiten.Image, fx *Effect) {
	t := float64(fx.Age) / float64(fx.life())
	r := float32(fx.Radius * math.Sqrt(t))
	fade := 1 - t
	c := fx.Tint
	x, y := float32(fx.Pos.X), float32(fx.Pos.Y)
	vector.FillCircle(dst, x, y, r, color.NRGBA{c.R, c.G, c.B, uint8(70 * fade)}, true)
	vector.StrokeCircle(dst, x, y, r, float32(2+4*fade), color.NRGBA{c.R, c.G, c.B, uint8(255 * fade)}, true)
}

// drawSpriteFx, hazır efekti pivot noktası Pos'a gelecek şekilde, ömrüne
// yayarak bir kez oynatır.
func (g *Game) drawSpriteFx(screen *ebiten.Image, fx *Effect) {
	art := g.fxArt(fx.Sprite)
	n := art.Sheet.Frames(0)
	col := min(fx.Age*n/fx.life(), n-1)
	scale := or1(fx.Scale)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-float64(art.Pivot.X), -float64(art.Pivot.Y))
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(fx.Pos.X, fx.Pos.Y)
	screen.DrawImage(art.Sheet.Frame(0, col), op)
}
