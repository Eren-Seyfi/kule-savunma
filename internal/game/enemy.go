package game

import "github.com/Eren-Seyfi/kule-savunma/internal/geom"

// Enemy, yol boyunca yürüyen düşman.
type Enemy struct {
	Pos    geom.Vec
	HP     float64
	MaxHP  float64
	Speed  float64 // piksel / tick
	Reward int

	Dead    bool // kule tarafından öldürüldü
	Escaped bool // yolun sonuna ulaştı

	next     int     // sıradaki yol noktasının indeksi
	traveled float64 // yolda katedilen toplam mesafe (piksel)
	wobble   float64 // yürüme animasyonu fazı
}

// NewEnemy, düşmanı yolun başına koyar.
func NewEnemy(l *Level, w WaveSpec) *Enemy {
	return &Enemy{
		Pos:    l.Waypoints[0],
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
	e.wobble += 0.25

	prev := e.Pos
	var arrived bool
	e.Pos, arrived = e.Pos.MoveToward(l.Waypoints[e.next], e.Speed)
	e.traveled += prev.Dist(e.Pos)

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
