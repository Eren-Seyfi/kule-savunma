package game

import "github.com/Eren-Seyfi/kule-savunma/internal/geom"

// EnemyKind, düşmanın görünüşü. Şimdilik sadece görsel; istatistikler
// dalgadan (WaveSpec) gelir.
type EnemyKind int

const (
	EnemyLeafbug EnemyKind = iota
	EnemyScorpion
	EnemyFirebug
	EnemyMagmaCrab

	enemyKindCount // her zaman en sonda kalmalı
)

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

// Update, düşmanı bir tick ilerletir.
func (e *Enemy) Update(l *Level) {
	if !e.Active() {
		return
	}
	e.Age++

	prev := e.Pos
	var arrived bool
	e.Pos, arrived = e.Pos.MoveToward(l.Waypoints[e.next], e.Speed)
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
