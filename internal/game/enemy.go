package game

import "github.com/Eren-Seyfi/kule-savunma/internal/geom"

// EnemyKind, düşman türü. Can ve hız dalgadan (WaveSpec) gelir;
// türün kendisi görünüşü ve uçup uçmadığını belirler.
type EnemyKind int

const (
	// Yerdekiler
	EnemyLeafbug EnemyKind = iota
	EnemyScorpion
	EnemyFirebug
	EnemyMagmaCrab
	// Uçanlar
	EnemyVoidButterfly
	EnemyFirewasp
	EnemyLocust
	EnemyClampbeetle

	enemyKindCount // her zaman en sonda kalmalı
)

// EnemySpec, bir düşman türünün sabit özellikleri.
type EnemySpec struct {
	Name   string
	Flying bool // uçanları sadece havayı vurabilen kuleler hedefler
}

var enemySpecs = [enemyKindCount]EnemySpec{
	EnemyLeafbug:       {Name: "Yaprak Böceği"},
	EnemyScorpion:      {Name: "Akrep"},
	EnemyFirebug:       {Name: "Ateş Böceği"},
	EnemyMagmaCrab:     {Name: "Magma Yengeci"},
	EnemyVoidButterfly: {Name: "Boşluk Kelebeği", Flying: true},
	EnemyFirewasp:      {Name: "Ateş Eşekarısı", Flying: true},
	EnemyLocust:        {Name: "Çekirge", Flying: true},
	EnemyClampbeetle:   {Name: "Kıskaç Böceği", Flying: true},
}

// Spec, türün özelliklerini döndürür.
func (k EnemyKind) Spec() EnemySpec { return enemySpecs[k] }

// Enemy, yol boyunca yürüyen düşman.
type Enemy struct {
	Kind   EnemyKind
	Pos    geom.Vec
	Dir    geom.Vec // son hareket yönü (birim vektör); sprite yönü için
	HP     float64
	MaxHP  float64
	Speed  float64 // piksel / tick
	Reward int

	Dead    bool // kule tarafından öldürüldü
	Escaped bool // yolun sonuna ulaştı

	Age      int     // doğduğundan beri geçen tick (animasyon için)
	next     int     // sıradaki yol noktasının indeksi
	traveled float64 // yolda katedilen toplam mesafe (piksel)

	slowFactor float64 // yavaşken hız çarpanı (0..1)
	slowTicks  int     // yavaşlığın kalan süresi
}

// NewEnemy, düşmanı yolun başına koyar.
func NewEnemy(l *Level, w WaveSpec) *Enemy {
	start := l.Waypoints[0]
	return &Enemy{
		Kind:   w.Kind,
		Pos:    start,
		Dir:    l.Waypoints[1].Sub(start).Normalize(),
		HP:     w.EnemyHP,
		MaxHP:  w.EnemyHP,
		Speed:  w.EnemySpeed,
		Reward: w.Reward,
		next:   1,
	}
}

// Active, düşman hâlâ oyunda mı (ölmedi ve kaçmadı)?
func (e *Enemy) Active() bool { return !e.Dead && !e.Escaped }

// Flying, düşman uçuyor mu?
func (e *Enemy) Flying() bool { return e.Kind.Spec().Flying }

// HitPos, mermilerin nişan aldığı nokta. Pos yerdeki konumdur (gölge);
// uçanların gövdesi flyHeight kadar yukarıda çizilir.
func (e *Enemy) HitPos() geom.Vec {
	if e.Flying() {
		return e.Pos.Add(geom.Vec{Y: -flyHeight})
	}
	return e.Pos
}

// Update, düşmanı bir tick ilerletir.
func (e *Enemy) Update(l *Level) {
	if !e.Active() {
		return
	}
	e.Age++

	speed := e.Speed
	if e.slowTicks > 0 {
		e.slowTicks--
		speed *= e.slowFactor
	}

	prev := e.Pos
	var arrived bool
	e.Pos, arrived = e.Pos.MoveToward(l.Waypoints[e.next], speed)
	step := e.Pos.Sub(prev)
	e.traveled += step.Len()
	if step != (geom.Vec{}) {
		e.Dir = step.Normalize()
	}

	if arrived {
		e.next++
		if e.next >= len(l.Waypoints) {
			e.Escaped = true
		}
	}
}

// Progress, yolda ne kadar ilerlediği. Kuleler en öndeki düşmanı seçer.
func (e *Enemy) Progress() float64 { return e.traveled }

// Hit, hasar uygular; can sıfıra inerse düşman ölür.
func (e *Enemy) Hit(dmg float64) {
	if !e.Active() {
		return
	}
	e.HP -= dmg
	if e.HP <= 0 {
		e.HP = 0
		e.Dead = true
	}
}

// Slow, düşmanı ticks boyunca factor hızına düşürür (0.5 = yarı hız).
// Birden çok şok kulesi aynı düşmanı vurursa etkiler çarpılmaz: en güçlü
// yavaşlatma geçerli olur, süresi en uzun olana uzar. Böylece düşman
// asla tamamen durdurulamaz.
func (e *Enemy) Slow(factor float64, ticks int) {
	if factor <= 0 || factor >= 1 || ticks <= 0 {
		return
	}
	if e.slowTicks == 0 || factor < e.slowFactor {
		e.slowFactor = factor
	}
	e.slowTicks = max(e.slowTicks, ticks)
}

// Slowed, düşman şu an yavaşlatılmış mı? (çizimde mavi görünür)
func (e *Enemy) Slowed() bool { return e.slowTicks > 0 }

// Corpse, ölen düşmanın ölüm animasyonu bitene kadar yerde kalan izi.
// Oyun mantığına katılmaz (hedef alınmaz, dalga bitişini geciktirmez).
type Corpse struct {
	Kind EnemyKind
	Pos  geom.Vec
	Dir  geom.Vec
	Age  int
}

func newCorpse(e *Enemy) *Corpse { return &Corpse{Kind: e.Kind, Pos: e.Pos, Dir: e.Dir} }

func (c *Corpse) Update()    { c.Age++ }
func (c *Corpse) Done() bool { return c.Age >= deathDuration }
