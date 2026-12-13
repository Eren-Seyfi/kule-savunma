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

// Maç içi mağaza: altınla alınan, tek kullanımlık eşyalar. Aynı eşya
// bir oyunda her alınışta biraz pahalanır; böylece altın biriktirip
// bombayla dalga temizlemek kule kurmaktan kârlı olmaz.
//
// İki tür eşya var. Alanlı eşyalar (Radius > 0: bomba, buz, paralı asker)
// fareyle yerleştirilir: seçilince nişan alınır, imlecin çevresinde etki
// alanı görünür, haritaya tıklanan yere düşer. Bedel atılınca ödenir;
// vazgeçmek (sağ tık / Esc) bedava. Diğerleri (iksir, boru) bütün
// haritayı etkiler ve hemen kullanılır.

type itemKind int

const (
	itemBomb   itemKind = iota // alandaki düşmanlara canlarının bir kısmı kadar hasar
	itemFreeze                 // alandaki düşmanları dondurur
	itemPotion                 // can verir
	itemHorn                   // kuleler bir süre daha sert vurur
	itemMerc                   // yola ölene dek savaşan bir şövalye konur (deploy.go)
	itemKindCount
)

type itemSpec struct {
	Name, Desc string
	Price      int // ilk alışın bedeli
	Key        ebiten.Key
	KeyLabel   string
	Fx         fxID
	Radius     float64     // etki alanının yarıçapı (piksel); 0 = bütün harita, hemen kullanılır
	Color      color.NRGBA // nişan dairesinin rengi
}

// Eşyaların değerleri.
const (
	bombRadius     = 1.75 * TileSize
	bombShare      = 0.5  // bombanın düşman canından götürdüğü pay
	bombBossShare  = 0.12 // bosslarda
	freezeRadius   = 2.25 * TileSize
	freezeItemTick = 5 * TPS
	potionLives    = 3
	hornTicks      = 15 * TPS
	hornBuff       = 0.5     // savaş borusunun hasar artışı (totemlerin üstüne eklenir)
	itemPriceStep  = 50      // her alışta bedel bu kadar yüzde artar
	itemFxMax      = 16      // bir eşyanın en çok bu kadar düşmanda efekti görünür
	blastTicks     = TPS / 2 // alan halkasının yayılma süresi
)

var itemSpecs = [itemKindCount]itemSpec{
	itemBomb: {Name: "Bomba", Desc: "Alana atılır: canın %50'si (boss %12)",
		Price: 120, Key: ebiten.Key1, KeyLabel: "1", Fx: fxBomb,
		Radius: bombRadius, Color: color.NRGBA{255, 110, 60, 255}},
	itemFreeze: {Name: "Buz Fırtınası", Desc: "Alana atılır: herkes 5 sn donar",
		Price: 90, Key: ebiten.Key2, KeyLabel: "2", Fx: fxFreeze,
		Radius: freezeRadius, Color: color.NRGBA{110, 200, 255, 255}},
	itemPotion: {Name: "Can İksiri", Desc: fmt.Sprintf("Hemen +%d can", potionLives),
		Price: 100, Key: ebiten.Key3, KeyLabel: "3", Fx: fxPotion},
	itemHorn: {Name: "Savaş Borusu", Desc: "Kuleler 15 sn %50 sert vurur",
		Price: 110, Key: ebiten.Key4, KeyLabel: "4", Fx: fxHorn},
	itemMerc: {Name: "Paralı Asker", Desc: "Yola konur, ölene dek dövüşür",
		Price: 150, Key: ebiten.Key5, KeyLabel: "5", Fx: fxRespawn,
		Radius: unitEngageRange, Color: colReinforce},
}

// thrown, eşya fareyle mi atılıyor (alanlı mı)?
func (k itemKind) thrown() bool { return itemSpecs[k].Radius > 0 }

// itemPrice, eşyanın bu oyundaki şimdiki bedeli.
func (g *Game) itemPrice(k itemKind) int {
	return itemSpecs[k].Price * (100 + itemPriceStep*g.itemsBought[k]) / 100
}

// itemUsable, eşya şu an alınabilir mi? Boru çalarken yenisi alınmaz.
func (g *Game) itemUsable(k itemKind) bool {
	return k != itemHorn || g.hornLeft == 0
}

// buyItem, mağazada eşya seçilince: alanlı eşyada nişan alınmaya başlanır
// (mağaza kapanır, harita görünsün), diğerleri hemen alınıp kullanılır.
func (g *Game) buyItem(k itemKind) {
	price := g.itemPrice(k)
	switch {
	case !g.itemUsable(k):
		g.showMessage(itemSpecs[k].Name + T(" şu an işe yaramaz"))
		return
	case !g.canAfford(price):
		g.showMessage(T("Yetersiz altın!"))
		return
	}
	if k.thrown() {
		g.aiming, g.aimItem, g.aimReinforce = true, k, false
		g.itemShopOpen, g.menuOpen, g.selected = false, false, nil
		g.showMessage(itemSpecs[k].Name + T(": hedefe tıkla, sağ tık iptal"))
		return
	}
	g.spend(price)
	g.itemsBought[k]++
	g.useItem(k)
}

// throwItem, nişan alınan eşyayı pos noktasına atar ve bedelini öder.
func (g *Game) throwItem(pos geom.Vec) {
	k := g.aimItem
	g.aiming = false
	price := g.itemPrice(k)
	if !g.canAfford(price) { // nişan alırken altın başka yere harcandıysa
		g.showMessage(T("Yetersiz altın!"))
		return
	}
	g.spend(price)
	g.itemsBought[k]++
	spec := itemSpecs[k]
	hit := 0
	for _, e := range g.enemies {
		if !e.Active() || e.HitPos().Dist(pos) > spec.Radius {
			continue
		}
		switch k {
		case itemBomb:
			share := bombShare
			if e.Kind.Spec().Boss {
				share = bombBossShare
			}
			e.damage(e.MaxHP * share) // patlama zırhı ve kalkanı deler
		case itemFreeze:
			e.Freeze(freezeItemTick)
		}
		if hit < itemFxMax {
			g.effects = append(g.effects, &Effect{Style: effectSprite, Sprite: spec.Fx, Pos: e.HitPos()})
		}
		hit++
	}
	// Düştüğü yerde patlama / buz bulutu ve alanın sınırına yayılan halka.
	g.effects = append(g.effects,
		&Effect{Style: effectSprite, Sprite: spec.Fx, Pos: pos, Scale: 2},
		&Effect{Style: effectBlast, Pos: pos, Radius: spec.Radius, Tint: spec.Color, Life: blastTicks})
	g.messageTimer = 0 // "hedefe tıkla" bildirimi kalkar
	switch k {
	case itemBomb:
		g.play(sound.BossDie)
		g.shake(0.6)
	case itemFreeze:
		g.play(sound.ShotIce)
	}
}

// cancelAim, nişan almaktan vazgeçer (bedel ödenmemişti).
func (g *Game) cancelAim() {
	g.aiming, g.aimReinforce = false, false
	g.messageTimer = 0
}

// useItem, bütün haritayı etkileyen eşyayı kullanır.
func (g *Game) useItem(k itemKind) {
	fx := itemSpecs[k].Fx
	switch k {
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

// aimInfo, nişan alınan şeyin etiketi, etki alanı ve rengi. Asker
// konuşlandırırken (troops) daire imlecin değil askerin ineceği yol
// karosunun çevresinde çizilir.
func (g *Game) aimInfo() (label string, radius float64, c color.NRGBA, troops bool) {
	if g.aimReinforce {
		return T("Takviye  bedava"), unitEngageRange, colReinforce, true
	}
	spec := itemSpecs[g.aimItem]
	label = fmt.Sprintf(T("%s  %d altın"), spec.Name, g.itemPrice(g.aimItem))
	return label, spec.Radius, spec.Color, g.aimItem == itemMerc
}

// drawAim, nişan alınırken imlecin çevresinde eşyanın etki alanını ve
// alandaki düşmanları gösterir. Asker konuşlandırırken yol uzaksa daire
// kırmızıya döner: oraya asker inemez.
func (g *Game) drawAim(dst *ebiten.Image) {
	if !g.aiming || g.screen != screenPlaying || g.mouseY >= hudTop {
		return
	}
	label, radius, c, troops := g.aimInfo()
	pos := geom.Vec{X: float64(g.mouseX), Y: float64(g.mouseY)}
	if troops {
		at, ok := g.deployPoint(pos)
		if ok {
			pos = at
		} else {
			c, label = colNoDeploy, T("Sadece yola")
		}
	}
	fill := color.NRGBA{c.R, c.G, c.B, 50}
	x, y, r := float32(pos.X), float32(pos.Y), float32(radius)
	vector.FillCircle(dst, x, y, r, fill, true)
	vector.StrokeCircle(dst, x, y, r, 2, c, true)
	for _, e := range g.enemies { // alandakiler halkayla işaretlenir
		if e.Active() && e.HitPos().Dist(pos) <= radius && (!troops || canFight(e)) {
			h := e.HitPos()
			vector.StrokeCircle(dst, float32(h.X), float32(h.Y), 14, 2, c, true)
		}
	}
	// Dairenin üstünde koyu zeminli etiket: çimde de karda da okunsun.
	w, _ := text.Measure(label, uiFace, 0)
	w = w*textBody + 12
	ly := max(pos.Y-float64(r)-lineH-8, 4)
	vector.FillRect(dst, float32(pos.X-w/2), float32(ly-2), float32(w), lineH+4, color.NRGBA{0, 0, 0, 170}, false)
	drawText(dst, label, pos.X, ly, textBody, c, text.AlignCenter)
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
	itemShopBtnW = 114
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
		g.menuOpen, g.selected, g.aiming, g.aimReinforce = false, nil, false, false
	}
}

// overItemShop, fare açık mağaza penceresinin üstünde mi?
func (g *Game) overItemShop() bool {
	return g.itemShopOpen && image.Pt(g.mouseX, g.mouseY).In(itemShopRect())
}

func (g *Game) itemShopButtons() []button {
	bs := []button{{
		rect: itemShopButtonRect(), label: T("Mağaza [M]"), keys: []ebiten.Key{ebiten.KeyM},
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
	drawText(dst, T("Mağaza"), float64(r.Min.X+itemShopPad+4), float64(r.Min.Y+itemShopPad), textBody, colGold, text.AlignStart)
	drawText(dst, T("Al ve hemen kullan"), float64(r.Max.X-itemShopPad-4), float64(r.Min.Y+itemShopPad), textBody, colDim, text.AlignEnd)
}

// drawItemRow: solda eşyanın efektinden bir kare, yanında ad ve bedel,
// altında ne yaptığı.
func (g *Game) drawItemRow(dst *ebiten.Image, k itemKind, r image.Rectangle) {
	spec := itemSpecs[k]
	icon := geom.Vec{X: float64(r.Min.X + 28), Y: float64(r.Min.Y + r.Dy()/2)}
	if k == itemMerc { // paralı asker: bekleyen şövalye
		drawSprite(dst, g.art.Knight.Frame(assets.UnitIdle, 0), icon.Add(geom.Vec{Y: -4}), 0, 1.2, false, 1)
	} else {
		art := g.fxArt(spec.Fx)
		drawSprite(dst, art.Sheet.Frame(0, art.Sheet.Frames(0)/2), icon, 0, 0.8, false, 1)
	}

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
	drawText(dst, fmt.Sprintf(T("%d altın"), price), float64(r.Max.X-10), y, textBody, priceClr, text.AlignEnd)
	drawText(dst, spec.Desc, x, y+lineH, textBody, colDim, text.AlignStart)
}
