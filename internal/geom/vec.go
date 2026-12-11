// Package geom, oyunda kullanılan küçük 2B vektör matematiğini içerir.
package geom

import "math"

// Vec, piksel uzayında bir nokta ya da yön.
type Vec struct{ X, Y float64 }

func (a Vec) Add(b Vec) Vec       { return Vec{a.X + b.X, a.Y + b.Y} }
func (a Vec) Sub(b Vec) Vec       { return Vec{a.X - b.X, a.Y - b.Y} }
func (a Vec) Scale(s float64) Vec { return Vec{a.X * s, a.Y * s} }
func (a Vec) Len() float64        { return math.Hypot(a.X, a.Y) }
func (a Vec) Dist(b Vec) float64  { return a.Sub(b).Len() }

// Normalize birim vektör döndürür; sıfır vektör için sıfır döner.
func (a Vec) Normalize() Vec {
	l := a.Len()
	if l == 0 {
		return Vec{}
	}
	return a.Scale(1 / l)
}

// FromAngle, verilen açıya (radyan) bakan birim vektör.
func FromAngle(rad float64) Vec { return Vec{math.Cos(rad), math.Sin(rad)} }

// Angle, vektörün x eksenine göre açısı (radyan).
func (a Vec) Angle() float64 { return math.Atan2(a.Y, a.X) }

// MoveToward, a'yı b'ye doğru en fazla step kadar ilerletir.
// Hedefe ulaşıldıysa ikinci dönüş değeri true olur.
func (a Vec) MoveToward(b Vec, step float64) (Vec, bool) {
	diff := b.Sub(a)
	if diff.Len() <= step {
		return b, true
	}
	return a.Add(diff.Normalize().Scale(step)), false
}
