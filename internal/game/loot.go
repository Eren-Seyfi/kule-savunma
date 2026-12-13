package game

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/Eren-Seyfi/kule-savunma/internal/assets"
	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
	"github.com/Eren-Seyfi/kule-savunma/internal/sound"
)

// Ganimet: bazı düşmanlar ölünce yere para ya da sandık düşürür.
// Oyuncu üstüne tıklayıp hemen toplayabilir; toplamazsa lootLife sonra
// kendiliğinden toplanır. Hiçbir ganimet kaybolmaz.

// lootKind, yerdeki ganimetin türü.
type lootKind int

const (
	lootSilver     lootKind = iota // gümüş para: ödülün yarısı
	lootGold                       // altın para: ödülün kendisi
	lootRuby                       // kızıl para: ödülün üç katı (nadir)
	lootChestWood                  // tahta sandık: altın
	lootChestBlack                 // demir sandık: çok altın (boss)
	lootChestGold                  // altın sandık: altın + elmas (nadir)
	lootChestIce                   // buz sandığı: elmas (çok nadir)
)

// chest, ganimet bir sandık mı?
func (k lootKind) chest() bool { return k >= lootChestWood }

// Ganimetin kuralları.
const (
	lootLife       = 6 * TPS // yerde kalma süresi; sonra kendiliğinden toplanır
	lootPickRadius = 0.45 * TileSize
	lootDropTicks  = TPS / 3 // düşme zıplamasının süresi
	chestOpenTicks = TPS / 2 // sandığın açılma animasyonu

	coinChance  = 0.22  // sıradan düşmanın para düşürme olasılığı
	chestChance = 0.025 // sıradan düşmanın sandık düşürme olasılığı (perk'siz)
)

// Loot, yerdeki bir para ya da sandık.
type Loot struct {
	Kind       lootKind
	Pos        geom.Vec
	Gold, Gems int
	Age        int

	opening int  // sandık açılıyorsa kalan tick (0 = kapalı)
	taken   bool // içindekiler oyuncuya geçti
	done    bool // ekrandan kalkabilir
}

// update, ganimeti bir tick yaşlandırır; süresi dolan kendiliğinden toplanır.
func (g *Game) updateLoot() {
	for _, l := range g.loot {
		l.Age++
		switch {
		case l.opening > 0:
			if l.opening--; l.opening == 0 {
				l.done = true
			}
		case !l.taken && l.Age >= lootLife:
			g.collectLoot(l)
		}
	}
}

// dropLoot, ölen düşmanın ganimetini (varsa) yere bırakır. Bölüm sonu
// bossu her zaman altın sandık, dev yengeç demir sandık bırakır;
// sıradan düşmanlar şansa bağlı para ya da sandık.
func (g *Game) dropLoot(e *Enemy) {
	spec := e.Kind.Spec()
	pos := e.Pos
	switch {
	case spec.Chapter:
		g.addLoot(lootChestGold, pos, 4*e.Reward, 3+g.def.Waves/5)
		return
	case spec.Boss:
		g.addLoot(lootChestBlack, pos, 3*e.Reward, 0)
		return
	}
	r := g.rng.Float64()
	if chest := chestChance * (1 + perkLuckStep*float64(g.perk(perkLuck))); r < chest {
		g.dropChest(pos)
		return
	} else if r >= chest+coinChance {
		return
	}
	bonus := 1 + perkBountyStep*float64(g.perk(perkBounty))
	value := func(mult float64) int { return max(1, int(math.Round(float64(e.Reward)*mult*bonus))) }
	switch c := g.rng.Float64(); {
	case c < 0.6:
		g.addLoot(lootSilver, pos, value(0.5), 0)
	case c < 0.92:
		g.addLoot(lootGold, pos, value(1), 0)
	default:
		g.addLoot(lootRuby, pos, value(3), 0)
	}
}

// dropChest, şans sandığı: çoğu tahta (altın), azı altın ya da buz
// sandığı (elmas da çıkar). Altın dalgayla artar.
func (g *Game) dropChest(pos geom.Vec) {
	w := g.wave
	switch c := g.rng.Float64(); {
	case c < 0.6:
		g.addLoot(lootChestWood, pos, 20+3*w, 0)
	case c < 0.85:
		g.addLoot(lootChestBlack, pos, 35+4*w, 0)
	case c < 0.96:
		g.addLoot(lootChestGold, pos, 25+3*w, 1)
	default:
		g.addLoot(lootChestIce, pos, 15+2*w, 2)
	}
}

func (g *Game) addLoot(k lootKind, pos geom.Vec, gold, gems int) {
	if !g.earnsGems() {
		gems = 0
	}
	// Ganimet yolun ortasında üst üste binmesin: biraz saçılır.
	pos = pos.Add(geom.Vec{X: (g.rng.Float64() - 0.5) * 20, Y: (g.rng.Float64() - 0.5) * 12})
	g.loot = append(g.loot, &Loot{Kind: k, Pos: pos, Gold: gold, Gems: gems})
}

// earnsGems, bu oyunda elmas kazanılabilir mi? Test modu ve test
// haritası ilerlemeye sayılmaz.
func (g *Game) earnsGems() bool { return !g.testMode && g.mapIndex != testMapIndex }

// collectLoot, ganimetin içindekileri oyuncuya verir. Sandık açılma
// animasyonunu oynatır, para hemen kalkar.
func (g *Game) collectLoot(l *Loot) {
	if l.taken {
		return
	}
	l.taken = true
	g.money += l.Gold
	g.effects = append(g.effects,
		&Effect{Style: effectSprite, Sprite: fxSparkle, Pos: l.Pos},
		&Effect{Style: effectFloatText, Pos: l.Pos.Add(geom.Vec{Y: -14}), Text: fmt.Sprintf("+%d", l.Gold), Life: floatTextTicks})
	if l.Gems > 0 {
		g.progress.Gems += l.Gems
		g.effects = append(g.effects,
			&Effect{Style: effectSprite, Sprite: fxGem, Pos: l.Pos.Add(geom.Vec{Y: -20})},
			&Effect{Style: effectFloatText, Pos: l.Pos.Add(geom.Vec{Y: -40}), Text: fmt.Sprintf(T("+%d elmas"), l.Gems), Life: floatTextTicks})
		g.showMessage(fmt.Sprintf(T("Sandıktan %d elmas çıktı!"), l.Gems))
		g.persist(T("Elmas kaydedilemedi!"))
	}
	g.play(sound.Coins)
	if l.Kind.chest() {
		l.opening = chestOpenTicks
	} else {
		l.done = true
	}
}

// collectAllLoot, yerdeki bütün ganimeti toplar (bölüm bitince).
func (g *Game) collectAllLoot() {
	for _, l := range g.loot {
		g.collectLoot(l)
	}
}

// lootAt, (x, y) noktasındaki toplanmamış ganimet (yoksa nil). Üst üste
// binenlerden en son düşen seçilir.
func (g *Game) lootAt(x, y int) *Loot {
	p := geom.Vec{X: float64(x), Y: float64(y)}
	for i := len(g.loot) - 1; i >= 0; i-- {
		l := g.loot[i]
		r := lootPickRadius
		if l.Kind.chest() {
			r *= 1.4
		}
		if !l.taken && l.Pos.Add(geom.Vec{Y: -10}).Dist(p) <= r {
			return l
		}
	}
	return nil
}

// pickLootAt, tıklanan noktadaki ganimeti toplar; topladıysa true.
func (g *Game) pickLootAt(x, y int) bool {
	l := g.lootAt(x, y)
	if l == nil {
		return false
	}
	g.collectLoot(l)
	return true
}

// --- Çizim ------------------------------------------------------------------

const (
	coinScale     = 2   // 16×16 para → 32×32
	chestScale    = 1.5 // 48×32 sandık → 72×48
	lootAnimTicks = 6   // ganimet animasyonunda bir kare (tick)
)

func (k lootKind) chestRow() int {
	return [...]int{
		lootChestWood: assets.ChestWood, lootChestBlack: assets.ChestBlack,
		lootChestGold: assets.ChestGold, lootChestIce: assets.ChestIce,
	}[k]
}

func (k lootKind) coinRow() int {
	return [...]int{lootSilver: assets.CoinSilver, lootGold: assets.CoinGold, lootRuby: assets.CoinRed}[k]
}

// drawLoot, yerdeki ganimeti çizer: düşerken zıplar, sonra para döner,
// sandık parlar. Açılan sandık açılma animasyonunu oynatıp söner.
func (g *Game) drawLoot(dst *ebiten.Image, l *Loot) {
	if l.done {
		return
	}
	pos := l.Pos
	if l.Age < lootDropTicks { // düşme yayı: yukarı fırlayıp yere iner
		t := float64(l.Age) / lootDropTicks
		pos.Y -= 28 * math.Sin(t*math.Pi)
	}
	g.drawShadow(dst, l.Pos, 0.5)
	if !l.Kind.chest() {
		sheet := g.art.Coins
		row := l.Kind.coinRow()
		frame := sheet.Frame(row, l.Age/lootAnimTicks%sheet.Frames(row))
		pos.Y -= 10 + 2*math.Sin(float64(l.Age)/9) // havada hafifçe süzülür
		drawSprite(dst, frame, pos, 0, coinScale, false, 1)
		return
	}
	sheet := g.art.Chests
	if g.def.Theme.Snow {
		sheet = g.art.ChestsSnow
	}
	row := assets.ChestRow(l.Kind.chestRow(), l.opening > 0)
	n := sheet.Frames(row)
	col := l.Age / (lootAnimTicks * 2) % n
	alpha := float32(1)
	if l.opening > 0 {
		done := chestOpenTicks - l.opening
		col = min(done*n/(chestOpenTicks/2), n-1)                      // ilk yarıda açılır
		alpha = float32(min(1, float64(l.opening)/(chestOpenTicks/2))) // ikinci yarıda söner
	}
	pos.Y -= 12
	drawSprite(dst, sheet.Frame(row, col), pos, 0, chestScale, false, alpha)
}
