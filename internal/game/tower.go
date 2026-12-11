package game

import (
	"math"

	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
)

// TowerKind, kule türü. Yeni bir kule eklemek için:
// buraya sabit, towerSpecs'e özellik, input.go'daki towerHotkeys'e tuş,
// render.go'daki towerArt'a görsel ekle.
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
	Splash      float64 // alan hasarı yarıçapı (piksel); 0 ise tek hedef
	BulletSpeed float64 // piksel / tick
	HitsAir     bool    // uçan düşmanları vurabilir mi?
}

// Dizi (map değil): indeksler sabit, sıralı gezilir ve derleyici
// eksik/fazla eleman sayısını yakalar. Mesafeler karo cinsinden yazılır.
var towerSpecs = [towerKindCount]TowerSpec{
	TowerArrow: {
		Name: "Okcu", Cost: 50, Range: 3 * TileSize, Cooldown: 24, Damage: 10,
		BulletSpeed: 11 * tilesPerSec, HitsAir: true,
	},
	TowerCannon: {
		Name: "Top", Cost: 100, Range: 2.5 * TileSize, Cooldown: 70, Damage: 22,
		Splash: 1.125 * TileSize, BulletSpeed: 6.5 * tilesPerSec,
	},
}

// Spec, türün özelliklerini döndürür.
func (k TowerKind) Spec() TowerSpec { return towerSpecs[k] }

// CanHit, bu türün mermisi düşmana hasar verebilir mi? Hem hedef
// seçiminde hem alan hasarında kullanılır; kural tek yerde durur.
func (k TowerKind) CanHit(e *Enemy) bool {
	return !e.Flying() || k.Spec().HitsAir
}

// Tower, haritaya yerleştirilmiş bir kule.
type Tower struct {
	Kind    TowerKind
	TX, TY  int
	Pos     geom.Vec // karonun merkezi; menzil buradan ölçülür
	Angle   float64  // silahın baktığı yön (radyan)
	FireAge int      // son atıştan beri geçen tick (animasyon için)

	cooldown int
}

// NewTower, (tx, ty) karesine yukarı bakan bir kule kurar.
func NewTower(kind TowerKind, tx, ty int) *Tower {
	return &Tower{
		Kind: kind, TX: tx, TY: ty, Pos: tileCenter(tx, ty),
		Angle:   -math.Pi / 2,
		FireAge: fireAnimTicks, // animasyon "bitmiş" başlasın
	}
}

// WeaponPos, silahın (ve merminin çıktığı noktanın) dünya konumu.
func (t *Tower) WeaponPos() geom.Vec { return t.Pos.Add(geom.Vec{Y: weaponOffsetY}) }

// Update, hedefe döner ve hazırsa ateş eder. Ateş ettiyse yeni mermiyi döndürür.
func (t *Tower) Update(enemies []*Enemy) *Projectile {
	if t.cooldown > 0 {
		t.cooldown--
	}
	if t.FireAge < fireAnimTicks {
		t.FireAge++
	}
	spec := t.Kind.Spec()

	target := t.findTarget(enemies, spec.Range)
	if target == nil {
		return nil
	}
	t.Angle = target.HitPos().Sub(t.WeaponPos()).Angle()

	if t.cooldown > 0 {
		return nil
	}
	t.cooldown = spec.Cooldown
	t.FireAge = 0
	return newProjectile(t.WeaponPos(), target, t.Kind)
}

// findTarget, menzildeki ve vurulabilen en önde giden düşmanı bulur.
func (t *Tower) findTarget(enemies []*Enemy, rng float64) *Enemy {
	var target *Enemy
	best := -1.0
	for _, e := range enemies {
		if !e.Active() || !t.Kind.CanHit(e) || t.Pos.Dist(e.Pos) > rng {
			continue
		}
		if p := e.Progress(); p > best {
			best, target = p, e
		}
	}
	return target
}
