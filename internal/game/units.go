package game

import (
	"math"

	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
)

// Kışla askerlerinin ortak ayarları.
const (
	unitSpeed       = 2.5 * tilesPerSec // piksel / tick (düşmanlara yetişsin)
	unitEngageRange = 1.1 * TileSize    // toplanma noktasından bu kadar uzaktaki düşmana saldırır
	unitLeash       = 1.6 * TileSize    // hedef bundan uzaklaşırsa bırakılır
	unitReach       = 16.0              // bu mesafede kılıç değer
	unitRespawn     = 10 * TPS          // ölen asker bu kadar sonra kışladan yeniden çıkar
	unitRegen       = 0.08              // boştayken saniyede azami canın bu oranı kadar iyileşir
	unitAttackTicks = 24                // saldırı animasyonunun süresi
	unitDeathTicks  = 40                // ölüm animasyonunun süresi
	enemyMeleeDPS   = 0.08              // düşman askere saniyede kendi azami canının bu oranı kadar vurur
	unitSpread      = 0.35 * TileSize   // askerlerin toplanma noktası çevresindeki aralığı
	rallyMaxDist    = 2.3 * TileSize    // kışla yola en çok bu kadar uzak olabilir (2 karo)
	unitHitFxEvery  = 2                 // her kaçıncı vuruşta kıvılcım çıksın
	unitCooldown    = TPS * 4 / 5       // iki kılıç darbesi arası
	unitHPBarWidth  = 24                // askerin can çubuğu
	unitIdleOffsetY = -6.0              // asker ayakları karonun ortasından biraz yukarıda
	unitSpawnOffset = TileSize / 2      // yeni asker kışlanın önünden çıkar
	unitSlotStart   = -math.Pi / 2.0    // ilk asker toplanma noktasının üstünde
)

// Unit, kışlanın ya da elle konuşlandırılan asker. Toplanma noktasında
// bekler; yakına gelen yer düşmanını durdurup kılıçla dövüşür. Kışlanın
// askeri ölürse bir süre sonra kışladan yeniden çıkar; elle konuşlandırılan
// (Tower == nil) asker ölünce ya da süresi dolunca gider.
type Unit struct {
	Tower *Tower // nil: elle konuşlandırıldı (takviye, paralı asker)
	Slot  int
	Pos   geom.Vec
	HP    float64
	MaxHP float64

	Target   *Enemy // dövüştüğü (ya da üstüne yürüdüğü) düşman
	FaceLeft bool
	Moving   bool

	Age       int
	AttackAge int // son darbeden beri geçen tick
	cooldown  int
	hits      int
	deadTicks int // ölünce sayılır: önce ölüm animasyonu, sonra bekleme

	// Kışlası olmayan askerin kendi değerleri (Tower == nil iken).
	rally  geom.Vec // toplanma noktası
	squad  int      // aynı noktaya konan asker sayısı
	damage float64  // darbe hasarı
	look   int      // görünüşü: kışla seviyesi gibi (2 = şövalye)
	life   int      // > 0: bu kadar tick sonra ayrılır; 0: ölene dek kalır
	gone   bool     // ayrıldı ya da cesedi kayboldu: listeden silinir

	// Kahraman için: bosslarla da dövüşür (onları durduramaz ama vurur)
	// ve verdiği hasarı sayar (deneyim).
	fightsBosses bool
	dealt        float64
}

// corpseTicks, ölen askerin cesedinin ekranda kaldığı süre.
const corpseTicks = unitDeathTicks + TPS

// Dead, asker ölü mü (yeniden doğmayı bekliyor)?
func (u *Unit) Dead() bool { return u.HP <= 0 }

// Home, askerin toplanma noktasındaki yeri.
func (u *Unit) Home() geom.Vec {
	rally, n := u.rally, u.squad
	if t := u.Tower; t != nil {
		rally, n = t.Rally, t.Stats().Units
	}
	if n <= 1 {
		return rally
	}
	a := unitSlotStart + float64(u.Slot)*2*math.Pi/float64(n)
	return rally.Add(geom.Vec{X: math.Cos(a) * unitSpread, Y: math.Sin(a) * unitSpread * 0.7})
}

// Look, askerin görünüş seviyesi (unitSheet için).
func (u *Unit) Look() int {
	if u.Tower != nil {
		return u.Tower.Level
	}
	return u.look
}

// hitDamage, askerin bir kılıç darbesinin hasarı. Kışla askeri totemden
// ve savaş borusundan güç alır.
func (u *Unit) hitDamage() float64 {
	if u.Tower != nil {
		return u.Tower.Stats().Damage * u.Tower.damageScale()
	}
	return u.damage
}

func newUnit(t *Tower, slot int) *Unit {
	hp := t.Stats().UnitHP
	return &Unit{
		Tower: t, Slot: slot, HP: hp, MaxHP: hp,
		Pos:       t.Pos.Add(geom.Vec{Y: unitSpawnOffset}),
		AttackAge: unitAttackTicks,
	}
}

// blocks, asker e'yi yolda tutuyor mu?
func (u *Unit) blocks(e *Enemy) bool {
	return !u.Dead() && u.Target == e && u.Pos.Dist(e.Pos) <= unitReach*1.5
}

// canFight, asker e ile dövüşebilir mi? Uçanlara kılıç yetişmez;
// bosslar askerleri ezip geçer.
func canFight(e *Enemy) bool {
	return e.Active() && !e.Flying() && !e.Kind.Spec().Boss && !e.Phased()
}

// canFight, bu asker e ile dövüşebilir mi? Kahraman bosslara da saldırır.
func (u *Unit) canFight(e *Enemy) bool {
	if u.fightsBosses && e.Kind.Spec().Boss {
		return e.Active() && !e.Flying() && !e.Phased()
	}
	return canFight(e)
}

// canBlock, asker e'yi yolda durdurabilir mi? Bosslar durmaz; havadaki
// sıçrayan da tutulamaz (inince yeniden tutulabilir).
func canBlock(e *Enemy) bool { return !e.Kind.Spec().Boss && !e.Leaping() }

// release, askerin tuttuğu düşmanı serbest bırakır.
func (u *Unit) release() {
	if u.Target != nil && u.Target.blocker == u {
		u.Target.blocker = nil
	}
	u.Target = nil
}

// Update, askeri bir tick ilerletir. Doğan efektleri döndürür.
func (u *Unit) Update(enemies []*Enemy) []*Effect {
	if u.gone {
		return nil
	}
	u.Age++
	if u.AttackAge < unitAttackTicks {
		u.AttackAge++
	}
	if u.Dead() {
		u.deadTicks++
		if u.Tower == nil { // elle konuşlandırılan asker geri dönmez
			u.gone = u.deadTicks > corpseTicks
			return nil
		}
		if u.deadTicks < unitRespawn {
			return nil
		}
		*u = *newUnit(u.Tower, u.Slot)
		return []*Effect{{Style: effectSprite, Sprite: fxRespawn, Pos: u.Pos}}
	}
	if u.life > 0 {
		if u.life--; u.life == 0 { // takviyenin süresi doldu: toz olup gider
			u.release()
			u.gone = true
			return []*Effect{{Style: effectSprite, Sprite: fxPoof, Pos: u.Pos}}
		}
	}
	return u.act(enemies, u.Home())
}

// act, yaşayan askerin bir tickteki işi: hedef seçer, home'a (ya da
// hedefe) yürür, dövüşür; boştaysa iyileşir. Kahraman da bunu kullanır.
func (u *Unit) act(enemies []*Enemy, home geom.Vec) []*Effect {
	if u.Target != nil && (!u.canFight(u.Target) || u.Target.Pos.Dist(home) > unitLeash) {
		u.release()
	}
	if u.Target == nil {
		u.Target = u.pickTarget(enemies, home)
	}
	if u.Target != nil && u.Target.blocker == nil && canBlock(u.Target) {
		u.Target.blocker = u
	}

	// Hedefe (yoksa yerine) yürü.
	dest := home
	if u.Target != nil {
		dest = u.Target.Pos
		if u.Pos.Dist(dest) <= unitReach {
			dest = u.Pos
		}
	}
	prev := u.Pos
	u.Pos, _ = u.Pos.MoveToward(dest, unitSpeed)
	step := u.Pos.Sub(prev)
	u.Moving = step.Len() > 0.01
	switch {
	case u.Target != nil && !u.Moving:
		u.FaceLeft = u.Target.Pos.X < u.Pos.X
	case math.Abs(step.X) > 0.05:
		u.FaceLeft = step.X < 0
	}

	if u.Target == nil {
		if !u.Moving {
			u.HP = min(u.MaxHP, u.HP+u.MaxHP*unitRegen/TPS)
		}
		return nil
	}
	return u.fight()
}

// pickTarget, toplanma noktasına en yakın, dövüşülebilen düşman. Başka
// bir askerin tutmadığı düşmanlar önce gelir.
func (u *Unit) pickTarget(enemies []*Enemy, home geom.Vec) *Enemy {
	var best *Enemy
	bestD, bestFree := math.Inf(1), false
	for _, e := range enemies {
		if !u.canFight(e) {
			continue
		}
		d := e.Pos.Dist(home)
		if d > unitEngageRange {
			continue
		}
		free := e.blocker == nil || e.blocker.Dead()
		if best == nil || (free && !bestFree) || (free == bestFree && d < bestD) {
			best, bestD, bestFree = e, d, free
		}
	}
	return best
}

// fight, hedef yakındaysa darbe vurur ve (tuttuğu düşmandan) darbe alır.
func (u *Unit) fight() []*Effect {
	e := u.Target
	if u.Pos.Dist(e.Pos) > unitReach*1.5 {
		return nil
	}
	if e.blocker == u {
		u.HP -= e.MaxHP * enemyMeleeDPS / TPS
		if u.Dead() {
			u.HP = 0
			u.deadTicks = 0
			u.release()
			return nil
		}
	}
	if u.cooldown > 0 {
		u.cooldown--
		return nil
	}
	u.cooldown = unitCooldown
	u.AttackAge = 0
	u.hits++
	hp := e.HP
	e.Hit(u.hitDamage())
	u.dealt += hp - max(e.HP, 0) // ölüm vuruşunun artanı sayılmaz
	credit(u.Tower, e, hp)       // kışla askerinin vuruşu kışlaya yazılır
	if u.hits%unitHitFxEvery == 0 {
		return []*Effect{{Style: effectSprite, Sprite: fxHit, Pos: e.HitPos()}}
	}
	return nil
}

// --- Game tarafı ----------------------------------------------------------

// rallyPoint, (tx, ty) karosundaki kışlanın askerlerini toplayacağı yer:
// en yakın yol karosunun ortası. Yakında yol yoksa ok == false.
func (g *Game) rallyPoint(tx, ty int) (geom.Vec, bool) {
	c := tileCenter(tx, ty)
	best, bestD := geom.Vec{}, math.Inf(1)
	for x := range GridW {
		for y := range GridH {
			if !g.level.IsPath(x, y) {
				continue
			}
			p := tileCenter(x, y)
			if d := p.Dist(c); d < bestD {
				best, bestD = p, d
			}
		}
	}
	return best.Add(geom.Vec{Y: unitIdleOffsetY}), bestD <= rallyMaxDist
}

// syncUnits, her kışlanın asker sayısını seviyesine uydurur: kurulumu
// biten kışla askerlerini çıkarır, yükseltilen kışlaya asker eklenir ve
// hepsinin canı yenilenir. Yıkılan kışlanın askerleri kaybolur.
func (g *Game) syncUnits() {
	alive := make(map[*Tower]int, len(g.towers))
	for _, t := range g.towers {
		alive[t] = 0
	}
	kept := g.units[:0]
	for _, u := range g.units {
		if u.Tower == nil { // elle konuşlandırılan: gidene dek kalır
			if u.gone {
				u.release()
			} else {
				kept = append(kept, u)
			}
			continue
		}
		if _, ok := alive[u.Tower]; !ok {
			u.release()
			continue
		}
		alive[u.Tower]++
		kept = append(kept, u)
	}
	clear(g.units[len(kept):])
	g.units = kept

	for _, t := range g.towers {
		if t.Kind.Spec().Attack != attackUnits || !t.Active() {
			continue
		}
		if !t.rallySet {
			t.Rally, _ = g.rallyPoint(t.TX, t.TY)
			t.rallySet = true
		}
		for slot := alive[t]; slot < t.Stats().Units; slot++ {
			g.units = append(g.units, newUnit(t, slot))
		}
		if t.unitLevel != t.Level { // yükseltme bitti: askerler güçlenir
			t.unitLevel = t.Level
			for _, u := range g.units {
				if u.Tower == t {
					u.MaxHP = t.Stats().UnitHP
					if !u.Dead() {
						u.HP = u.MaxHP
					}
				}
			}
		}
	}
}

// updateUnits, askerleri bir tick ilerletir.
func (g *Game) updateUnits() {
	g.syncUnits()
	for _, u := range g.units {
		g.effects = append(g.effects, u.Update(g.enemies)...)
	}
}
