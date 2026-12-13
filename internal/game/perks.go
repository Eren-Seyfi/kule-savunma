package game

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/Eren-Seyfi/kule-savunma/internal/assets"
	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
	"github.com/Eren-Seyfi/kule-savunma/internal/sound"
)

// Hazine odası: elmasla alınan kalıcı güçlendirmeler (perk). Gelişim
// ağacı yeni kuleler açar; hazine odası ise her oyunu biraz kolaylaştırır.
// Güçlendirmeler test haritasında geçmez.

type perkKind int

const (
	perkTreasure perkKind = iota // başlangıç altını
	perkWalls                    // başlangıç canı
	perkLuck                     // sandık düşme şansı
	perkBounty                   // paraların değeri
	perkKindCount
)

// Güçlendirmelerin seviye başına etkisi.
const (
	perkTreasureStep = 30   // altın
	perkWallsStep    = 3    // can
	perkLuckStep     = 0.5  // sandık şansı çarpanı (+%50)
	perkBountyStep   = 0.25 // para değeri çarpanı (+%25)
)

type perkSpec struct {
	ID     string // kayıttaki kalıcı kimlik: sonradan DEĞİŞTİRME
	Name   string
	Prices []int // seviye seviye bedel; uzunluğu en yüksek seviye
	// Effect, lvl seviyesindeki toplam etkinin kısa yazısı.
	Effect func(lvl int) string
	// Icon, kartın solundaki resim (ganimet sayfalarından).
	Icon func(a *assets.Art, age int) *ebiten.Image
}

var perkSpecs = [perkKindCount]perkSpec{
	perkTreasure: {
		ID: "hazine", Name: "Hazine", Prices: []int{15, 30, 60},
		Effect: func(l int) string { return fmt.Sprintf(T("Başlangıç altını +%d"), l*perkTreasureStep) },
		Icon:   chestIcon(assets.ChestWood),
	},
	perkWalls: {
		ID: "surlar", Name: "Surlar", Prices: []int{20, 40, 80},
		Effect: func(l int) string { return fmt.Sprintf(T("Başlangıç canı +%d"), l*perkWallsStep) },
		Icon:   chestIcon(assets.ChestBlack),
	},
	perkLuck: {
		ID: "sans", Name: "Şanslı Sandık", Prices: []int{25, 50, 90},
		Effect: func(l int) string { return fmt.Sprintf(T("Sandık şansı +%%%.0f"), float64(l)*perkLuckStep*100) },
		Icon:   chestIcon(assets.ChestGold),
	},
	perkBounty: {
		ID: "bereket", Name: "Bereket", Prices: []int{15, 35, 70},
		Effect: func(l int) string { return fmt.Sprintf(T("Paraların değeri +%%%.0f"), float64(l)*perkBountyStep*100) },
		Icon: func(a *assets.Art, age int) *ebiten.Image {
			return a.Coins.Frame(assets.CoinGold, age/6%a.Coins.Frames(assets.CoinGold))
		},
	},
}

func chestIcon(kind int) func(a *assets.Art, age int) *ebiten.Image {
	return func(a *assets.Art, age int) *ebiten.Image {
		row := assets.ChestRow(kind, false)
		return a.Chests.Frame(row, age/12%a.Chests.Frames(row))
	}
}

func (k perkKind) maxLevel() int { return len(perkSpecs[k].Prices) }

// perk, güçlendirmenin bu oyunda geçen seviyesi. Test modunda hepsi en
// üst seviyede; test haritasında hiçbiri geçmez (değerleri sabit kalsın).
func (g *Game) perk(k perkKind) int {
	if g.mapIndex == testMapIndex || g.mapIndex == tutorialMapIndex {
		return 0
	}
	return g.perkLevel(k)
}

// perkLevel, güçlendirmenin hazine odasında görünen seviyesi: kayıttaki
// seviye, test modunda en üst seviye.
func (g *Game) perkLevel(k perkKind) int {
	if g.testMode {
		return k.maxLevel()
	}
	return g.progress.Perk(perkSpecs[k].ID)
}

// perkPrice, bir sonraki seviyenin bedeli (son seviyedeyse 0).
func (g *Game) perkPrice(k perkKind) int {
	if lvl := g.perkLevel(k); lvl < k.maxLevel() {
		return perkSpecs[k].Prices[lvl]
	}
	return 0
}

// buyPerk, güçlendirmeyi bir seviye yükseltir ve kaydeder.
func (g *Game) buyPerk(k perkKind) {
	price := g.perkPrice(k)
	if price == 0 || !g.progress.BuyPerk(perkSpecs[k].ID, price, k.maxLevel()) {
		return
	}
	g.sys.perkFx = perkFlash{kind: k, age: 0, on: true}
	g.play(sound.Coins)
	g.persist(T("Satın alma kaydedilemedi!"))
}

// perkFlash, hazine odasında az önce alınan güçlendirmenin kartında
// oynayan parıltı.
type perkFlash struct {
	kind perkKind
	age  int
	on   bool
}

// updatePerkFx, parıltıyı ilerletir (ekran ne olursa olsun gerçek zamanda).
func (g *Game) updatePerkFx() {
	f := &g.sys.perkFx
	if !f.on {
		return
	}
	if f.age++; f.age >= fxTicks(fxPerk) {
		f.on = false
	}
}

// --- Ekran ----------------------------------------------------------------

const (
	perkCardW   = 560
	perkCardH   = 132
	perkCardGap = 24
	perkTop     = 170
)

func perkCardRect(k perkKind) image.Rectangle {
	left := ScreenWidth/2 - perkCardW - perkCardGap/2
	x := left + int(k)%2*(perkCardW+perkCardGap)
	y := perkTop + int(k)/2*(perkCardH+perkCardGap)
	return image.Rect(x, y, x+perkCardW, y+perkCardH)
}

// openPerks, hazine odasını açar; Geri dönünce from'a dönülür.
func (g *Game) openPerks(from Screen) {
	g.sys.perksBack = from
	g.screen = screenPerks
}

func (g *Game) perkButtons() []button {
	var bs []button
	for k := range perkKindCount {
		price := g.perkPrice(k)
		bs = append(bs, button{
			rect:    perkCardRect(k),
			label:   perkSpecs[k].Name,
			enabled: price > 0 && g.progress.Gems >= price,
			content: func(dst *ebiten.Image, r image.Rectangle) { g.drawPerkCard(dst, k, r) },
			action:  func() { g.buyPerk(k) },
		})
	}
	y := perkCardRect(perkKindCount-1).Max.Y + 40
	return append(bs, buttonRow(y, []menuItem{
		{T("Geri"), []ebiten.Key{ebiten.KeyBackspace}, func() { g.screen = g.sys.perksBack }},
	})...)
}

func (g *Game) drawPerks(dst *ebiten.Image) {
	vector.FillRect(dst, 0, 0, ScreenWidth, ScreenHeight, colOverlay, false)
	drawText(dst, T("Hazine Odası"), ScreenWidth/2, 40, textTitle, colGold, text.AlignCenter)
	g.drawGemCount(dst, ScreenWidth/2, 94, text.AlignCenter)
	drawText(dst, T("Kalıcı güçlendirmeler: her oyunda geçerli. Elmas sandıklardan da çıkar."),
		ScreenWidth/2, perkTop-36, textBody, colDim, text.AlignCenter)
}

// drawPerkCard: solda simge, yanında ad ve seviye noktaları, altında
// şimdiki ve bir sonraki etki, en altta bedel.
func (g *Game) drawPerkCard(dst *ebiten.Image, k perkKind, r image.Rectangle) {
	spec := perkSpecs[k]
	lvl, maxLvl := g.perkLevel(k), k.maxLevel()
	age := g.sys.clock
	icon := geom.Vec{X: float64(r.Min.X + 64), Y: float64(r.Min.Y + r.Dy()/2)}
	drawSprite(dst, spec.Icon(g.art, age), icon, 0, 2.2, false, 1)
	if f := g.sys.perkFx; f.on && f.kind == k {
		art := g.fxArt(fxPerk)
		n := art.Sheet.Frames(0)
		drawSprite(dst, art.Sheet.Frame(0, min(f.age*n/fxTicks(fxPerk), n-1)), icon, 0, 2, false, 1)
	}

	x, y := float64(r.Min.X+136), float64(r.Min.Y+12)
	drawText(dst, spec.Name, x, y, textBody, colGold, text.AlignStart)
	// Seviye noktaları: dolu = alınmış.
	for i := range maxLvl {
		cx := float32(r.Max.X - 24 - (maxLvl-1-i)*22)
		clr := color.Color(colBorder)
		if i < lvl {
			clr = colGood
		}
		vector.FillCircle(dst, cx, float32(y)+lineH/2, 7, clr, true)
	}
	now := T("Henüz alınmadı")
	if lvl > 0 {
		now = spec.Effect(lvl)
	}
	drawText(dst, now, x, y+lineH+8, textBody, colText, text.AlignStart)
	if lvl >= maxLvl {
		drawText(dst, T("En üst seviye"), x, y+2*lineH+16, textBody, colGood, text.AlignStart)
		return
	}
	price := g.perkPrice(k)
	clr := color.Color(colGem)
	if g.progress.Gems < price {
		clr = colWarn
	}
	next := fmt.Sprintf(T("Sonraki: %s"), spec.Effect(lvl+1))
	drawText(dst, next, x, y+2*lineH+16, textBody, colDim, text.AlignStart)
	s := fmt.Sprint(price)
	w, _ := text.Measure(s, uiFace, 0)
	right := float64(r.Max.X - 16)
	drawGem(dst, float32(right-w*textBody-12), float32(y+2*lineH+16)+lineH/2, 8)
	drawText(dst, s, right, y+2*lineH+16, textBody, clr, text.AlignEnd)
}
