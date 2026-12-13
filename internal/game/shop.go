package game

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/Eren-Seyfi/kule-savunma/internal/save"
	"github.com/Eren-Seyfi/kule-savunma/internal/sound"
)

// Elmas ve gelişim ağacı. Altın bir oyunun içinde harcanır, oyun bitince
// sıfırlanır; elmas ise kalıcıdır: haritalar kazanılınca gelir, ağaçta
// yeni kule türleri açmaya harcanır. Başta sadece Okçu açıktır.

var colGem = color.RGBA{120, 210, 255, 255}

// victoryGems, bir zaferin elmas ödülü: haritanın uzunluğu ve zorluğu
// (dalga × can çarpanı) artı kalan can. Aynı haritayı yeniden kazanmak
// yarısını verir; böylece kolay haritada elmas biriktirmek cazip olmaz.
func victoryGems(m MapDef, lives int, firstWin bool) int {
	gems := int(math.Round(3*float64(m.Waves)*m.HPScale)) + min(max(lives, 0), startLives)
	if !firstWin {
		gems /= 2
	}
	return gems
}

// Gelişim ağacı: her kule bir dal, dalda üç düğüm: kulenin kendisi (I),
// Seviye II ve Seviye III. Bir düğüm ancak öncekisi açıksa alınabilir.
// Oyunda kule, ağaçta açılmış seviyeye kadar yükseltilebilir.

// levelPrice, k kulesinin lvl. seviyesinin (0 = kule) ağaçtaki bedeli.
// Okçu bedava gelir ama seviyeleri bedavaya gelmez.
func levelPrice(k TowerKind, lvl int) int {
	p := k.Spec().Price
	switch lvl {
	case 0:
		return p
	case 1:
		return max(20, p/2)
	}
	return max(40, p)
}

// levelKey, düğümün kayıttaki kimliği: kule için "cannon", seviyeleri
// için "cannon:2", "cannon:3".
func levelKey(k TowerKind, lvl int) string {
	if lvl == 0 {
		return k.Spec().Key
	}
	return fmt.Sprintf("%s:%d", k.Spec().Key, lvl+1)
}

// ownsLevel, ağaçta k kulesinin lvl. düğümü açık mı?
// Test modunda ağacın tamamı açık sayılır (elmas sınırsız).
func (g *Game) ownsLevel(k TowerKind, lvl int) bool {
	return g.testMode || levelPrice(k, lvl) == 0 || g.progress.Owns(levelKey(k, lvl))
}

// ownsTower, kule türü oyuncunun elinde mi (baştan açık ya da satın alınmış)?
func (g *Game) ownsTower(k TowerKind) bool { return g.ownsLevel(k, 0) }

// canUseLevel, bu oyunda k kulesi lvl. seviyeye çıkabilir mi? Test modu
// ve test haritası bütün ağacı açar.
func (g *Game) canUseLevel(k TowerKind, lvl int) bool {
	return g.ownsLevel(k, lvl) || g.testMode || g.mapIndex == testMapIndex || g.tutorialTower(k)
}

// canUseTower, bu oyunda bu kule kurulabilir mi?
func (g *Game) canUseTower(k TowerKind) bool { return g.canUseLevel(k, 0) }

// nodeState, ağaçtaki bir düğümün durumu.
type nodeState int

const (
	nodeOwned  nodeState = iota // açık
	nodeReady                   // alınabilir
	nodeShort                   // öncekisi açık ama elmas yetmiyor
	nodeLocked                  // önce bir önceki düğüm açılmalı
)

func (g *Game) nodeState(k TowerKind, lvl int) nodeState {
	switch {
	case g.ownsLevel(k, lvl):
		return nodeOwned
	case lvl > 0 && !g.ownsLevel(k, lvl-1):
		return nodeLocked
	case g.progress.Gems < levelPrice(k, lvl):
		return nodeShort
	}
	return nodeReady
}

// buyLevel, düğümü elmasla açar ve kaydeder.
func (g *Game) buyLevel(k TowerKind, lvl int) {
	if g.nodeState(k, lvl) != nodeReady || !g.progress.Buy(levelKey(k, lvl), levelPrice(k, lvl)) {
		return
	}
	g.play(sound.Coins)
	g.persist(T("Satın alma kaydedilemedi!"))
}

// persist, ilerlemeyi diske yazar; yazamazsa oyuncuya failMsg gösterir.
func (g *Game) persist(failMsg string) {
	if g.saveProgress == nil {
		return
	}
	if err := g.saveProgress(g.progress); err != nil {
		g.showMessage(failMsg)
	}
}

// migrateProgress, mağazadan önceki bir kaydı dönüştürür: o zamana kadar
// kazanılmış haritaların elmasını bir kerede verir. Böylece ileri
// bölümlere gelmiş bir oyuncu sadece Okçu'yla kalmaz. Dönüştürülmüş
// kaydın Towers'ı nil değildir; işlem bir daha yapılmaz.
func migrateProgress(p *save.Progress) (granted int) {
	if p.Towers != nil {
		return 0
	}
	p.Towers = []string{}
	for id, best := range p.Best {
		if m, ok := mapByID(id); ok {
			granted += victoryGems(m, best, true)
		}
	}
	p.Gems += granted
	return granted
}

// mapByID, kayıttaki kimliğin harita tanımı (bölüm ya da "seed-N").
func mapByID(id string) (MapDef, bool) {
	for _, m := range maps {
		if m.ID == id {
			return m, true
		}
	}
	if n, ok := strings.CutPrefix(id, "seed-"); ok {
		if seed, err := strconv.ParseUint(n, 10, 64); err == nil && seed > 0 {
			return seedMap(seed), true
		}
	}
	return MapDef{}, false
}

// --- Gelişim ağacı ekranı --------------------------------------------------

// Ağaç iki sütunda dallar: solda kule simgesi, sağında üç düğüm
// oklarla bağlı. Altta üstüne gelinen düğümün değerleri ve "Geri".
const (
	treeTop     = 150
	treeRowH    = 80
	treeRows    = (int(towerKindCount) + 1) / 2
	treeColW    = 600
	treeColGap  = 40
	treeIconW   = 70
	treeNodeW   = 140
	treeNodeH   = 64
	treeLinkW   = 30
	treeInfoY   = treeTop + treeRows*treeRowH + 4
	treeBottomY = treeInfoY + 36
)

// openShop, gelişim ağacını açar; Geri dönünce from'a dönülür.
func (g *Game) openShop(from Screen) {
	g.sys.shopBack = from
	g.screen = screenShop
}

// treeBranchOrigin, k kulesinin dalının sol üst köşesi.
func treeBranchOrigin(k TowerKind) image.Point {
	left := (ScreenWidth - 2*treeColW - treeColGap) / 2
	col, row := int(k)/treeRows, int(k)%treeRows
	return image.Pt(left+col*(treeColW+treeColGap), treeTop+row*treeRowH)
}

// treeNodeRect, k kulesinin lvl. düğümü.
func treeNodeRect(k TowerKind, lvl int) image.Rectangle {
	o := treeBranchOrigin(k)
	x := o.X + treeIconW + lvl*(treeNodeW+treeLinkW)
	y := o.Y + (treeRowH-treeNodeH)/2 - 6
	return image.Rect(x, y, x+treeNodeW, y+treeNodeH)
}

// nodeLabel, düğümün başlığı: ilk düğüm kulenin adı, sonrakiler seviye.
func nodeLabel(k TowerKind, lvl int) string {
	if lvl == 0 {
		return k.Spec().Name
	}
	return T("Seviye ") + roman(lvl+1)
}

func (g *Game) shopButtons() []button {
	var bs []button
	for k := range towerKindCount {
		for lvl := range maxLevel {
			bs = append(bs, button{
				rect:    treeNodeRect(k, lvl),
				label:   k.Spec().Name + " " + roman(lvl+1),
				enabled: g.nodeState(k, lvl) == nodeReady,
				content: func(dst *ebiten.Image, r image.Rectangle) { g.drawTreeNode(dst, k, lvl, r) },
				action:  func() { g.buyLevel(k, lvl) },
			})
		}
	}
	return append(bs, buttonRow(treeBottomY, []menuItem{
		{T("Geri"), []ebiten.Key{ebiten.KeyBackspace}, func() { g.screen = g.sys.shopBack }},
	})...)
}

// hoveredNode, fare bir düğümün üstündeyse o düğüm.
func (g *Game) hoveredNode() (TowerKind, int, bool) {
	for k := range towerKindCount {
		for lvl := range maxLevel {
			if image.Pt(g.mouseX, g.mouseY).In(treeNodeRect(k, lvl)) {
				return k, lvl, true
			}
		}
	}
	return 0, 0, false
}

func (g *Game) drawShop(dst *ebiten.Image) {
	vector.FillRect(dst, 0, 0, ScreenWidth, ScreenHeight, colOverlay, false)
	drawText(dst, T("Gelişim Ağacı"), ScreenWidth/2, 40, textTitle, colGold, text.AlignCenter)
	g.drawGemCount(dst, ScreenWidth/2, 94, text.AlignCenter)
	drawText(dst, T("Kuleleri ve seviyelerini elmasla aç. Her düğüm bir öncekini ister."),
		ScreenWidth/2, treeTop-28, textBody, colDim, text.AlignCenter)

	for k := range towerKindCount {
		o := treeBranchOrigin(k)
		alpha := float32(1)
		if !g.ownsTower(k) {
			alpha = 0.45
		}
		g.drawTowerIcon(dst, k, image.Pt(o.X+treeIconW/2-4, o.Y+(treeRowH-treeNodeH)/2-6+8), alpha)
		// Düğümleri bağlayan oklar: açık düğümden çıkan ok altın rengi.
		for lvl := 1; lvl < maxLevel; lvl++ {
			a, b := treeNodeRect(k, lvl-1), treeNodeRect(k, lvl)
			clr := color.Color(colBorder)
			if g.ownsLevel(k, lvl-1) {
				clr = colGold
			}
			y := float32(a.Min.Y + a.Dy()/2)
			vector.StrokeLine(dst, float32(a.Max.X), y, float32(b.Min.X)-4, y, 3, clr, true)
			vector.StrokeLine(dst, float32(b.Min.X)-10, y-6, float32(b.Min.X)-3, y, 3, clr, true)
			vector.StrokeLine(dst, float32(b.Min.X)-10, y+6, float32(b.Min.X)-3, y, 3, clr, true)
		}
	}

	// Üstüne gelinen düğümün o seviyedeki değerleri.
	if k, lvl, ok := g.hoveredNode(); ok {
		info := fmt.Sprintf("%s %s: %s", k.Spec().Name, roman(lvl+1), statLine(k, k.Spec().Levels[lvl]))
		if lvl == maxLevel-1 { // III. seviye bir dal seçimi açar
			info = fmt.Sprintf(T("%s III: %s ya da %s"), k.Spec().Name, k.Branch(0).Name, k.Branch(1).Name)
		}
		w, _ := text.Measure(info, uiFace, 0)
		w = w*textBody + 24
		vector.FillRect(dst, float32(ScreenWidth/2-w/2), float32(treeInfoY-4), float32(w), lineH+8, colPanel, false)
		drawText(dst, info, ScreenWidth/2, float64(treeInfoY), textBody, colText, text.AlignCenter)
	}
}

// drawTreeNode: üstte başlık, altta durum (açık / bedel / kilitli).
func (g *Game) drawTreeNode(dst *ebiten.Image, k TowerKind, lvl int, r image.Rectangle) {
	st := g.nodeState(k, lvl)
	title := color.Color(colText)
	if st == nodeLocked {
		title = colDim
	}
	if st == nodeOwned {
		vector.StrokeRect(dst, float32(r.Min.X)+1, float32(r.Min.Y)+1, float32(r.Dx())-2, float32(r.Dy())-2, 2, colGood, false)
		title = colGold
	}
	cx := float64(r.Min.X + r.Dx()/2)
	drawText(dst, nodeLabel(k, lvl), cx, float64(r.Min.Y+8), textBody, title, text.AlignCenter)
	y := float64(r.Min.Y + 34)
	switch st {
	case nodeOwned:
		drawText(dst, T("Açık"), cx, y, textBody, colGood, text.AlignCenter)
	case nodeLocked:
		drawText(dst, T("Kilitli"), cx, y, textBody, colDim, text.AlignCenter)
	default:
		clr := color.Color(colGem)
		if st == nodeShort {
			clr = colWarn
		}
		s := fmt.Sprint(levelPrice(k, lvl))
		w, _ := text.Measure(s, uiFace, 0)
		left := cx - (w*textBody+20)/2
		drawGem(dst, float32(left)+7, float32(y)+lineH/2, 8)
		drawText(dst, s, left+20, y, textBody, clr, text.AlignStart)
	}
}

// drawGem, (cx, cy) merkezli, yarıçapı rad olan bir elmas (eşkenar dörtgen).
func drawGem(dst *ebiten.Image, cx, cy, rad float32) {
	var p vector.Path
	p.MoveTo(cx, cy-rad)
	p.LineTo(cx+rad*0.8, cy)
	p.LineTo(cx, cy+rad)
	p.LineTo(cx-rad*0.8, cy)
	p.Close()
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(colGem)
	vector.FillPath(dst, &p, &vector.FillOptions{}, op)
	op = &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(color.RGBA{30, 60, 90, 255})
	vector.StrokePath(dst, &p, &vector.StrokeOptions{Width: 2, LineJoin: vector.LineJoinRound}, op)
}

// drawGemCount, "◆ 120 elmas" göstergesi (test modunda "◆ sınırsız
// elmas"); x, align'a göre yazının başı/ortası/sonu.
func (g *Game) drawGemCount(dst *ebiten.Image, x, y float64, align text.Align) {
	s := fmt.Sprintf(T("%d elmas"), g.progress.Gems)
	if g.testMode {
		s = T("sınırsız elmas")
	}
	w, _ := text.Measure(s, uiFace, 0)
	w = w*textBody + 22 // elmas simgesi + boşluk
	left := x
	switch align {
	case text.AlignCenter:
		left = x - w/2
	case text.AlignEnd:
		left = x - w
	}
	drawGem(dst, float32(left)+8, float32(y)+lineH/2, 9)
	drawText(dst, s, left+22, y, textBody, colGem, text.AlignStart)
}
