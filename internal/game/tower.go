package game

import (
	"math"

	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
)

// TowerKind, kule türü. Yeni bir kule eklemek için:
// buraya sabit, towerSpecs'e özellik, input.go'daki towerHotkeys'e tuş ekle.
type TowerKind int

const (
	TowerArrow  TowerKind = iota // hızlı, tek hedef
	TowerCannon                  // yavaş, alan hasarı

	towerKindCount // her zaman en sonda kalmalı
)

// TowerSpec, bir kule türünün sabit özellikleri.
type TowerSpec struct {
	Name        string
	Cost        int
	Range       float64 // piksel
	Cooldown    int     // atışlar arası tick (TPS = 1 saniye)
	Damage      float64
	Splash      float64 // alan hasarı yarıçapı; 0 ise tek hedef
	BulletSpeed float64 // piksel / tick
}

// Dizi (map değil): indeksler sabit, sıralı gezilir ve derleyici
// eksik/fazla eleman sayısını yakalar.
var towerSpecs = [towerKindCount]TowerSpec{
	TowerArrow:  {Name: "Okcu", Cost: 50, Range: 96, Cooldown: 24, Damage: 10, BulletSpeed: 6},
	TowerCannon: {Name: "Top", Cost: 100, Range: 80, Cooldown: 70, Damage: 22, Splash: 36, BulletSpeed: 3.5},
}

// Spec, türün özelliklerini döndürür.
func (k TowerKind) Spec() TowerSpec { return towerSpecs[k] }

// Tower, haritaya yerleştirilmiş bir kule.
type Tower struct {
	Kind   TowerKind
	TX, TY int
	Pos    geom.Vec
	Angle  float64 // namlunun baktığı yön (radyan)

	cooldown int
}

// NewTower, (tx, ty) karesine yukarı bakan bir kule kurar.
func NewTower(kind TowerKind, tx, ty int) *Tower {
	return &Tower{Kind: kind, TX: tx, TY: ty, Pos: tileCenter(tx, ty), Angle: -math.Pi / 2}
}

// Update, hedefe döner ve hazırsa ateş eder. Ateş ettiyse yeni mermiyi döndürür.
func (t *Tower) Update(enemies []*Enemy) *Projectile {
	if t.cooldown > 0 {
		t.cooldown--
	}
	spec := t.Kind.Spec()

	target := t.findTarget(enemies, spec.Range)
	if target == nil {
		return nil
	}
	t.Angle = target.Pos.Sub(t.Pos).Angle()

	if t.cooldown > 0 {
		return nil
	}
	t.cooldown = spec.Cooldown
	muzzle := t.Pos.Add(geom.FromAngle(t.Angle).Scale(muzzleOffset))
	return newProjectile(muzzle, target, t.Kind)
}

// findTarget, menzildeki en önde giden düşmanı bulur.
func (t *Tower) findTarget(enemies []*Enemy, rng float64) *Enemy {
	var target *Enemy
	best := -1.0
	for _, e := range enemies {
		if !e.Active() || t.Pos.Dist(e.Pos) > rng {
			continue
		}
		if p := e.Progress(); p > best {
			best, target = p, e
		}
	}
	return target
}
