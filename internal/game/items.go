package game

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
	"github.com/Eren-Seyfi/kule-savunma/internal/sound"
)

// Maç içi mağaza: altınla alınan, tek kullanımlık eşyalar. Aynı eşya
// bir oyunda her alınışta biraz pahalanır; böylece altın biriktirip
// bombayla dalga temizlemek kule kurmaktan kârlı olmaz.

type itemKind int

const (
	itemBomb   itemKind = iota // bütün düşmanlara canlarının bir kısmı kadar hasar
	itemFreeze                 // bütün düşmanları dondurur
	itemPotion                 // can verir
	itemHorn                   // kuleler bir süre daha sert vurur
	itemKindCount
)

type itemSpec struct {
	Name, Desc string
	Price      int // ilk alışın bedeli
	Key        ebiten.Key
	KeyLabel   string
	Fx         fxID
}

var itemSpecs = [itemKindCount]itemSpec{
	itemBomb:   {"Bomba", "Her düşmana canının %35'i (boss %8)", 120, ebiten.Key1, "1", fxBomb},
	itemFreeze: {"Buz Fırtınası", "Bütün düşmanlar 4 sn donar", 90, ebiten.Key2, "2", fxFreeze},
	itemPotion: {"Can İksiri", fmt.Sprintf("+%d can", potionLives), 100, ebiten.Key3, "3", fxPotion},
	itemHorn:   {"Savaş Borusu", "Kuleler 15 sn %50 sert vurur", 110, ebiten.Key4, "4", fxHorn},
}

// Eşyaların değerleri.
const (
	bombShare      = 0.35 // bombanın düşman canından götürdüğü pay
	bombBossShare  = 0.08 // bosslarda
	freezeItemTick = 4 * TPS
	potionLives    = 3
	hornTicks      = 15 * TPS
	hornBuff       = 0.5 // savaş borusunun hasar artışı (totemlerin üstüne eklenir)
	itemPriceStep  = 50  // her alışta bedel bu kadar yüzde artar
	itemFxMax      = 16  // bir eşyanın en çok bu kadar düşmanda efekti görünür
)

// itemPrice, eşyanın bu oyundaki şimdiki bedeli.
func (g *Game) itemPrice(k itemKind) int {
	return itemSpecs[k].Price * (100 + itemPriceStep*g.itemsBought[k]) / 100
}

// itemUsable, eşya şu an işe yarar mı? Bomba ve buz, haritada düşman
// yokken boşa gider.
func (g *Game) itemUsable(k itemKind) bool {
	switch k {
	case itemBomb, itemFreeze:
		return len(g.enemies) > 0
	case itemHorn:
		return g.hornLeft == 0
	}
	return true
}

// buyItem, eşyayı alır ve hemen kullanır.
func (g *Game) buyItem(k itemKind) {
	price := g.itemPrice(k)
	switch {
	case !g.itemUsable(k):
		g.showMessage(itemSpecs[k].Name + " şu an işe yaramaz")
		return
	case !g.canAfford(price):
		g.showMessage("Yetersiz altın!")
		return
	}
	g.spend(price)
	g.itemsBought[k]++
	g.useItem(k)
}

func (g *Game) useItem(k itemKind) {
	fx := itemSpecs[k].Fx
	switch k {
	case itemBomb:
		for i, e := range g.enemies {
			share := bombShare
			if e.Kind.Spec().Boss {
				share = bombBossShare
			}
			e.damage(e.MaxHP * share) // patlama zırhı ve kalkanı deler
			if i < itemFxMax {
				g.effects = append(g.effects, &Effect{Style: effectSprite, Sprite: fx, Pos: e.HitPos(), Scale: 1.5})
			}
		}
		g.play(sound.BossDie)
		g.shake(0.6)
	case itemFreeze:
		for i, e := range g.enemies {
			e.Freeze(freezeItemTick)
			if i < itemFxMax {
				g.effects = append(g.effects, &Effect{Style: effectSprite, Sprite: fx, Pos: e.HitPos()})
			}
		}
		g.play(sound.ShotIce)
	case itemPotion:
		g.lives += potionLives
		for _, r := range g.level.Routes { // çıkış kapılarında parlar
			end := r.Waypoints[len(r.Waypoints)-1]
			g.effects = append(g.effects, &Effect{Style: effectSprite, Sprite: fx, Pos: clampToMap(end), Scale: 2})
		}
		g.play(sound.Heal)
	case itemHorn:
		g.hornLeft = hornTicks
		for _, t := range g.towers {
			if t.Kind.Spec().Attack != attackNone {
				g.effects = append(g.effects, &Effect{Style: effectSprite, Sprite: fx, Pos: t.WeaponPos()})
			}
		}
		g.play(sound.WaveStart)
	}
	g.showMessage(itemSpecs[k].Name + "!")
}

// clampToMap, harita dışındaki bir noktayı (kapının dışı) kenara çeker.
func clampToMap(p geom.Vec) geom.Vec {
	const m = TileSize / 2
	return geom.Vec{X: min(max(p.X, m), ScreenWidth-m), Y: min(max(p.Y, m), hudTop-m)}
}

// --- Mağaza penceresi --------------------------------------------------------

// Mağaza düğmesi 1. sütunun altında; pencere onun üstünde, haritanın
// sol alt köşesinde açılır.
const (
	itemShopBtnW = 190
	itemShopBtnH = 32
	itemRowW     = 470
	itemRowH     = 58
	itemRowGap   = 6
	itemShopPad  = 8
	itemShopHead = 30
)

func itemShopButtonRect() image.Rectangle {
	y := ScreenHeight - itemShopBtnH - panelPad
	return image.Rect(col1X, y, col1X+itemShopBtnW, y+itemShopBtnH)
}

// itemShopRect, açık mağaza penceresinin kutusu.
func itemShopRect() image.Rectangle {
	h := 2*itemShopPad + itemShopHead + int(itemKindCount)*(itemRowH+itemRowGap) - itemRowGap
	w := itemRowW + 2*itemShopPad
	return image.Rect(panelPad, hudTop-panelPad-h, panelPad+w, hudTop-panelPad)
}

func itemRowRect(k itemKind) image.Rectangle {
	r := itemShopRect()
	y := r.Min.Y + itemShopPad + itemShopHead + int(k)*(itemRowH+itemRowGap)
	return image.Rect(r.Min.X+itemShopPad, y, r.Max.X-itemShopPad, y+itemRowH)
}

// toggleItemShop, mağazayı açar/kapatır. Mağaza ile kurma menüsü aynı
// anda açık olmaz (ikisi de 1-4 tuşlarını kullanır).
func (g *Game) toggleItemShop() {
	g.itemShopOpen = !g.itemShopOpen
	if g.itemShopOpen {
		g.menuOpen, g.selected = false, nil
	}
}

// overItemShop, fare açık mağaza penceresinin üstünde mi?
func (g *Game) overItemShop() bool {
	return g.itemShopOpen && image.Pt(g.mouseX, g.mouseY).In(itemShopRect())
}

func (g *Game) itemShopButtons() []button {
	bs := []button{{
		rect: itemShopButtonRect(), label: "Mağaza [M]", keys: []ebiten.Key{ebiten.KeyM},
		enabled: true, active: g.itemShopOpen, action: g.toggleItemShop,
	}}
	if !g.itemShopOpen {
		return bs
	}
	for k := range itemKindCount {
		bs = append(bs, button{
			rect:    itemRowRect(k),
			label:   itemSpecs[k].Name,
			keys:    []ebiten.Key{itemSpecs[k].Key},
			enabled: g.canAfford(g.itemPrice(k)) && g.itemUsable(k),
			content: func(dst *ebiten.Image, r image.Rectangle) { g.drawItemRow(dst, k, r) },
			action:  func() { g.buyItem(k) },
		})
	}
	return bs
}

// drawItemShop, mağaza penceresinin zemini ve başlığı (satırlar düğme).
func (g *Game) drawItemShop(dst *ebiten.Image) {
	r := itemShopRect()
	vector.FillRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), color.NRGBA{24, 26, 40, 235}, false)
	vector.StrokeRect(dst, float32(r.Min.X)+1, float32(r.Min.Y)+1, float32(r.Dx())-2, float32(r.Dy())-2, 2, colBorder, false)
	drawText(dst, "Mağaza", float64(r.Min.X+itemShopPad+4), float64(r.Min.Y+itemShopPad), textBody, colGold, text.AlignStart)
	drawText(dst, "Al ve hemen kullan", float64(r.Max.X-itemShopPad-4), float64(r.Min.Y+itemShopPad), textBody, colDim, text.AlignEnd)
}

// drawItemRow: solda eşyanın efektinden bir kare, yanında ad ve bedel,
// altında ne yaptığı.
func (g *Game) drawItemRow(dst *ebiten.Image, k itemKind, r image.Rectangle) {
	spec := itemSpecs[k]
	art := g.fxArt(spec.Fx)
	frame := art.Sheet.Frame(0, art.Sheet.Frames(0)/2)
	drawSprite(dst, frame, geom.Vec{X: float64(r.Min.X + 28), Y: float64(r.Min.Y + r.Dy()/2)}, 0, 0.8, false, 1)

	price := g.itemPrice(k)
	nameClr, priceClr := color.Color(colText), color.Color(colGold)
	switch {
	case !g.canAfford(price):
		nameClr, priceClr = colDim, colWarn
	case !g.itemUsable(k):
		nameClr = colDim
	}
	x, y := float64(r.Min.X+58), float64(r.Min.Y+6)
	drawText(dst, fmt.Sprintf("%s [%s]", spec.Name, spec.KeyLabel), x, y, textBody, nameClr, text.AlignStart)
	drawText(dst, fmt.Sprintf("%d altın", price), float64(r.Max.X-10), y, textBody, priceClr, text.AlignEnd)
	drawText(dst, spec.Desc, x, y+lineH, textBody, colDim, text.AlignStart)
}
