package game

import (
	"image/color"
	"math"

	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Kulelere karşı düşman yetenekleri: lanetçi kuleyi susturur, kuşatmacı
// taş fırlatıp kulenin canını yer. İkisi de kuleleri görmesi gerektiği
// için Enemy.Update'te değil burada, oyun düzeyinde işler.
const (
	hexEvery        = 4 * TPS        // lanetçinin iki laneti arası
	hexRange        = 2.5 * TileSize // lanetin menzili
	hexStunTicks    = 3 * TPS        // susturmanın süresi
	stunImmuneTicks = 2 * TPS        // susturma bitince bağışıklık

	siegeEvery  = 5 * TPS        // kuşatmacının iki atışı arası
	siegeRange  = 3 * TileSize   // taşın menzili
	siegeDamage = 0.15           // taşın kuleden götürdüğü can (canın oranı)
	rockTicks   = TPS * 3 / 5    // taşın havada kaldığı süre
	rockArc     = 0.5 * TileSize // taşın yayının tepe yüksekliği
)

var (
	colHex  = color.NRGBA{170, 90, 255, 255}
	colRock = color.NRGBA{120, 105, 90, 255}
)

// rock, kuşatmacının fırlattığı, havadaki taş. Kuleye düşünce hasar verir;
// kule o arada satılır ya da yıkılırsa boşa düşer.
type rock struct {
	from, to geom.Vec
	tower    *Tower
	age      int
}

// enemySkills, lanetçilerin ve kuşatmacıların yeteneklerini işletir,
// havadaki taşları ilerletir.
func (g *Game) enemySkills() {
	for _, e := range g.enemies {
		s := e.Kind.Spec()
		if !e.Active() || e.Frozen() || e.Leaping() || (!s.Hex && !s.Siege) {
			continue
		}
		if s.Hex {
			g.castHex(e)
		} else {
			g.throwRock(e)
		}
	}
	g.updateRocks()
}

// ready, yeteneğin zamanlayıcısını doldurur; dolduysa true döner.
// Zamanlayıcı, yetenek bir hedef bulup kullanılana dek dolu bekler.
func (e *Enemy) ready(every int) bool {
	if e.skillTimer < every {
		e.skillTimer++
	}
	return e.skillTimer >= every
}

// castHex, lanet hazırsa menzildeki en yakın, ateş eden ve susturulabilen
// kuleyi susturur.
func (g *Game) castHex(e *Enemy) {
	if !e.ready(hexEvery) {
		return
	}
	t := g.nearestTower(e.Pos, hexRange, func(t *Tower) bool {
		return !t.Kind.Support() && t.stunTicks == 0 && t.stunImmune == 0
	})
	if t == nil || !t.Stun(hexStunTicks) {
		return
	}
	e.skillTimer = 0
	g.effects = append(g.effects,
		&Effect{Style: effectBlast, Pos: e.HitPos(), Radius: TileSize / 2, Tint: colHex, Life: blastTicks},
		&Effect{Style: effectBlast, Pos: t.Pos, Radius: TileSize * 0.7, Tint: colHex, Life: blastTicks})
}

// throwRock, taş hazırsa menzildeki en yakın kuleye taş fırlatır.
func (g *Game) throwRock(e *Enemy) {
	if !e.ready(siegeEvery) {
		return
	}
	t := g.nearestTower(e.Pos, siegeRange, func(*Tower) bool { return true })
	if t == nil {
		return
	}
	e.skillTimer = 0
	g.rocks = append(g.rocks, &rock{from: e.HitPos(), to: t.Pos, tower: t})
}

// updateRocks, taşları ilerletir; düşen taş, kulesi hâlâ ayaktaysa onu
// yıpratır (gerekirse yıkar).
func (g *Game) updateRocks() {
	live := g.rocks[:0]
	for _, r := range g.rocks {
		if r.age++; r.age < rockTicks {
			live = append(live, r)
			continue
		}
		g.effects = append(g.effects, &Effect{Style: effectSprite, Sprite: fxPoof, Pos: r.to})
		if !g.hasTower(r.tower) {
			continue
		}
		if r.tower.Batter(siegeDamage) {
			g.removeTower(r.tower)
			g.showMessage(r.tower.Kind.Spec().Name + T(" yıkıldı!"))
			g.shake(0.15)
		}
	}
	clear(g.rocks[len(live):]) // atılan taşlar kuleye bağlı kalmasın
	g.rocks = live
}

// hasTower, t hâlâ haritada mı?
func (g *Game) hasTower(t *Tower) bool {
	for _, o := range g.towers {
		if o == t {
			return true
		}
	}
	return false
}

// nearestTower, pos'a rng içindeki, kurulumu bitmiş ve ok'un kabul ettiği
// en yakın kule (yoksa nil).
func (g *Game) nearestTower(pos geom.Vec, rng float64, ok func(*Tower) bool) *Tower {
	var best *Tower
	bestD := math.Inf(1)
	for _, t := range g.towers {
		if t.Busy() || !ok(t) {
			continue
		}
		if d := t.Pos.Dist(pos); d <= rng && d < bestD {
			best, bestD = t, d
		}
	}
	return best
}

// pos, taşın o anki konumu: düz çizgide ilerler, üstüne yay eklenir.
func (r *rock) pos() geom.Vec {
	p := float64(r.age) / rockTicks
	at := r.from.Add(r.to.Sub(r.from).Scale(p))
	at.Y -= 4 * rockArc * p * (1 - p)
	return at
}

// drawRocks, havadaki taşları gölgeleriyle çizer.
func (g *Game) drawRocks(screen *ebiten.Image) {
	for _, r := range g.rocks {
		p := float64(r.age) / rockTicks
		ground := r.from.Add(r.to.Sub(r.from).Scale(p))
		vector.FillCircle(screen, float32(ground.X), float32(ground.Y), 4, color.NRGBA{0, 0, 0, 70}, true)
		at := r.pos()
		vector.FillCircle(screen, float32(at.X), float32(at.Y), 6, colRock, true)
		vector.StrokeCircle(screen, float32(at.X), float32(at.Y), 6, 1.5, color.NRGBA{60, 50, 40, 255}, true)
	}
}
