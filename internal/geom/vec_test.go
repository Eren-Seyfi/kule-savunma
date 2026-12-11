package geom

import (
	"math"
	"testing"
)

func TestNormalize(t *testing.T) {
	if got := (Vec{}).Normalize(); got != (Vec{}) {
		t.Fatalf("sıfır vektör normalize = %v, beklenen sıfır", got)
	}
	if got := (Vec{3, 4}).Normalize().Len(); math.Abs(got-1) > 1e-9 {
		t.Fatalf("uzunluk = %v, beklenen 1", got)
	}
}

func TestMoveToward(t *testing.T) {
	tests := []struct {
		name    string
		from    Vec
		to      Vec
		step    float64
		want    Vec
		arrived bool
	}{
		{"yarı yolda", Vec{0, 0}, Vec{10, 0}, 4, Vec{4, 0}, false},
		{"tam ulaşır", Vec{0, 0}, Vec{3, 4}, 5, Vec{3, 4}, true},
		{"aşmaz", Vec{0, 0}, Vec{1, 0}, 100, Vec{1, 0}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, arrived := tt.from.MoveToward(tt.to, tt.step)
			if got != tt.want || arrived != tt.arrived {
				t.Fatalf("MoveToward = (%v, %v), beklenen (%v, %v)", got, arrived, tt.want, tt.arrived)
			}
		})
	}
}
