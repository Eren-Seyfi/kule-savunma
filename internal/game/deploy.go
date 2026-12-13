package game

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
	"github.com/Eren-Seyfi/kule-savunma/internal/sound"
)

// Elle asker konuşlandırma. Kışlanın askerlerinden farkı: bir kuleye
// bağlı değiller, oyuncu onları yolda istediği yere koyar.
//
//   - Takviye [T]: bedava, ama bekleme süresi var. İki piyade gelir,
//     bir süre savaşıp gider. Gücü dalgayla artar ki geç dalgada da işe
//     yarasın.
//   - Paralı Asker (mağaza, [5]): altınla alınan bir şövalye. Ölene dek
//     kalır; her alışta pahalanır.
//
// İkisi de bomba gibi fareyle yerleştirilir (aiming): tıklanan noktaya
// en yakın yol karosuna iner. Yakında yol yoksa nişan sürer, bedel
// ödenmez.

// Takviye ve paralı askerin değerleri.
const (
	reinforceCooldown = 20 * TPS
	reinforceLife     = 25 * TPS
	reinforceCount    = 2
	reinforceHP       = 90.0 // + dalga başına reinforceHPStep
	reinforceHPStep   = 10.0
	reinforceDmg      = 10.0 // + dalga başına reinforceDmgStep
	reinforceDmgStep  = 1.0

	mercHP     = 320.0
	mercDamage = 26.0

	deploySnap = 0.9 * TileSize // tıklanan nokta yola en çok bu kadar uzak olabilir
)

// Asker nişanının renkleri: inebilir / yol uzak.
var (
	colReinforce = color.NRGBA{120, 220, 120, 255}
	colNoDeploy  = color.NRGBA{255, 90, 80, 255}
)

// deployPoint, pos'a en yakın yol karosunun ortası (askerin duracağı yer).
// Yol deploySnap'ten uzaksa ok == false.
func (g *Game) deployPoint(pos geom.Vec) (geom.Vec, bool) {
	best, bestD := geom.Vec{}, math.Inf(1)
	cx, cy := int(pos.X)/TileSize, int(pos.Y)/TileSize
	for x := cx - 1; x <= cx+1; x++ {
		for y := cy - 1; y <= cy+1; y++ {
			if !inBounds(x, y) || !g.level.IsPath(x, y) {
				continue
			}
			c := tileCenter(x, y)
			if d := c.Dist(pos); d < bestD {
				best, bestD = c, d
			}
		}
	}
	return best.Add(geom.Vec{Y: unitIdleOffsetY}), bestD <= deploySnap
}

// deploy, at noktasına n kişilik bir bölük indirir.
func (g *Game) deploy(at geom.Vec, n int, hp, damage float64, look, life int) {
	for slot := range n {
		u := &Unit{
			Slot: slot, HP: hp, MaxHP: hp, AttackAge: unitAttackTicks,
			rally: at, squad: n, damage: damage, look: look, life: life,
		}
		u.Pos = u.Home()
		g.units = append(g.units, u)
		g.effects = append(g.effects, &Effect{Style: effectSprite, Sprite: fxRespawn, Pos: u.Pos})
	}
}

// reinforceReady, takviye çağrılabilir mi? Test modunda beklenmez.
func (g *Game) reinforceReady() bool { return g.reinforceIn == 0 || g.testMode }

// startReinforce, takviye düğmesine basılınca nişan almaya başlar.
func (g *Game) startReinforce() {
	if !g.reinforceReady() {
		g.showMessage(fmt.Sprintf(T("Takviye %d sn sonra hazır"), (g.reinforceIn+TPS-1)/TPS))
		return
	}
	if g.aiming && g.aimReinforce { // ikinci basış vazgeçer
		g.cancelAim()
		return
	}
	g.aiming, g.aimReinforce = true, true
	g.itemShopOpen, g.menuOpen, g.selected = false, false, nil
	g.showMessage(T("Takviye: yola tıkla, sağ tık iptal"))
}

// callReinforce, takviyeyi pos'a en yakın yol karosuna indirir.
func (g *Game) callReinforce(pos geom.Vec) {
	at, ok := g.deployPoint(pos)
	if !ok {
		g.showMessage(T("Askerler sadece yola inebilir"))
		return // nişan sürer
	}
	w := float64(max(g.wave, 1))
	g.deploy(at, reinforceCount, reinforceHP+reinforceHPStep*w, reinforceDmg+reinforceDmgStep*w, 0, reinforceLife)
	g.reinforceIn = reinforceCooldown
	g.aiming, g.aimReinforce = false, false
	g.messageTimer = 0
	g.play(sound.WaveStart)
}

// placeMerc, nişan alınan paralı askeri pos'a en yakın yol karosuna koyar
// ve bedelini öder.
func (g *Game) placeMerc(pos geom.Vec) {
	at, ok := g.deployPoint(pos)
	if !ok {
		g.showMessage(T("Askerler sadece yola inebilir"))
		return
	}
	g.aiming = false
	price := g.itemPrice(itemMerc)
	if !g.canAfford(price) {
		g.showMessage(T("Yetersiz altın!"))
		return
	}
	g.spend(price)
	g.itemsBought[itemMerc]++
	g.deploy(at, 1, mercHP, mercDamage, 2, 0)
	g.messageTimer = 0
	g.play(sound.BuildDone)
}

// aimClick, nişan alınırken haritaya tıklanınca: takviye iner, paralı
// asker konur ya da eşya atılır.
func (g *Game) aimClick(pos geom.Vec) {
	switch {
	case g.aimReinforce:
		g.callReinforce(pos)
	case g.aimItem == itemMerc:
		g.placeMerc(pos)
	default:
		g.throwItem(pos)
	}
}

// reinforceButtonRect, takviye düğmesi: mağaza düğmesinin sağında. Bekleme
// süresi yazısı ("Takviye 20 sn") mağazanınkinden uzun: düğme de geniş.
func reinforceButtonRect() image.Rectangle {
	const w = 152
	r := itemShopButtonRect()
	return image.Rect(r.Max.X+8, r.Min.Y, r.Max.X+8+w, r.Max.Y)
}

func (g *Game) reinforceButton() button {
	label := T("Takviye [T]")
	if !g.reinforceReady() {
		label = fmt.Sprintf(T("Takviye %d sn"), (g.reinforceIn+TPS-1)/TPS)
	}
	return button{
		rect: reinforceButtonRect(), label: label, keys: []ebiten.Key{ebiten.KeyT},
		enabled: g.reinforceReady(), active: g.aiming && g.aimReinforce, action: g.startReinforce,
	}
}
