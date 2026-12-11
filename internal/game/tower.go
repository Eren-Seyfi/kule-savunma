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
	TowerArrow  TowerKind = iota // hızlı, tek hedef, havayı da vurur
	TowerCannon                  // yavaş, alan hasarı, sadece yer

	towerKindCount // her zaman en sonda kalmalı
)

// maxLevel: kulelerin seviye sayısı (I, II, III). Görsel paketiyle aynı.
const maxLevel = 3

// TowerLevel, bir kulenin tek bir seviyedeki değerleri.
type TowerLevel struct {
	Cost     int     // bu seviyeye çıkmanın bedeli (I için kurulum bedeli)
	Range    float64 // piksel
	Cooldown int     // atışlar arası tick (TPS = 1 saniye)
	Damage   float64
	Splash   float64 // alan hasarı yarıçapı (piksel); 0 ise tek hedef
}

// TowerSpec, bir kule türünün sabit özellikleri.
type TowerSpec struct {
	Name        string
	BulletSpeed float64 // piksel / tick
	HitsAir     bool    // uçan düşmanları vurabilir mi?
	Levels      [maxLevel]TowerLevel
}

// Dizi (map değil): indeksler sabit, sıralı gezilir ve derleyici
// eksik/fazla eleman sayısını yakalar. Mesafeler karo cinsinden yazılır.
var towerSpecs = [towerKindCount]TowerSpec{
	TowerArrow: {
		Name: "Okçu", BulletSpeed: 11 * tilesPerSec, HitsAir: true,
		Levels: [maxLevel]TowerLevel{
			{Cost: 50, Range: 3 * TileSize, Cooldown: 24, Damage: 10},
			{Cost: 60, Range: 3.5 * TileSize, Cooldown: 20, Damage: 16},
			{Cost: 100, Range: 4 * TileSize, Cooldown: 16, Damage: 26},
		},
	},
	TowerCannon: {
		Name: "Mancınık", BulletSpeed: 6.5 * tilesPerSec,
		Levels: [maxLevel]TowerLevel{
			{Cost: 100, Range: 2.5 * TileSize, Cooldown: 70, Damage: 22, Splash: 1.125 * TileSize},
			{Cost: 110, Range: 2.75 * TileSize, Cooldown: 62, Damage: 36, Splash: 1.25 * TileSize},
			{Cost: 170, Range: 3 * TileSize, Cooldown: 54, Damage: 55, Splash: 1.4 * TileSize},
		},
	},
}

// Spec, türün özelliklerini döndürür.
func (k TowerKind) Spec() TowerSpec { return towerSpecs[k] }

// BuildCost, türün kurulum bedeli (I. seviye).
func (k TowerKind) BuildCost() int { return towerSpecs[k].Levels[0].Cost }

// CanHit, bu türün mermisi düşmana hasar verebilir mi? Hem hedef
// seçiminde hem alan hasarında kullanılır; kural tek yerde durur.
func (k TowerKind) CanHit(e *Enemy) bool {
	return !e.Flying() || k.Spec().HitsAir
}

// Tower, haritaya yerleştirilmiş bir kule.
type Tower struct {
	Kind     TowerKind
	Level    int // 0 = I, 1 = II, 2 = III
	TX, TY   int
	Pos      geom.Vec // karonun merkezi; menzil buradan ölçülür
	Angle    float64  // silahın baktığı yön (radyan)
	FireAge  int      // son atıştan beri geçen tick (animasyon için)
	Invested int      // kuruluş + yükseltmelere harcanan toplam altın

	cooldown int
}

// NewTower, (tx, ty) karesine yukarı bakan I. seviye bir kule kurar.
func NewTower(kind TowerKind, tx, ty int) *Tower {
	return &Tower{
		Kind: kind, TX: tx, TY: ty, Pos: tileCenter(tx, ty),
		Angle:    -math.Pi / 2,
		FireAge:  fireAnimTicks, // animasyon "bitmiş" başlasın
		Invested: kind.BuildCost(),
	}
}

// Stats, kulenin şu anki seviyesindeki değerleri.
func (t *Tower) Stats() TowerLevel { return t.Kind.Spec().Levels[t.Level] }

// CanUpgrade, bir üst seviye var mı?
func (t *Tower) CanUpgrade() bool { return t.Level+1 < maxLevel }

// UpgradeCost, bir üst seviyenin bedeli (son seviyede 0).
func (t *Tower) UpgradeCost() int {
	if !t.CanUpgrade() {
		return 0
	}
	return t.Kind.Spec().Levels[t.Level+1].Cost
}

// Upgrade, kuleyi bir seviye yükseltir. Parayı çağıran düşer.
func (t *Tower) Upgrade() {
	if !t.CanUpgrade() {
		return
	}
	t.Invested += t.UpgradeCost()
	t.Level++
}

// SellValue, kule satılınca geri verilecek altın.
func (t *Tower) SellValue() int {
	return int(math.Round(float64(t.Invested) * sellRefund))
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
	stats := t.Stats()

	target := t.findTarget(enemies, stats.Range)
	if target == nil {
		return nil
	}
	t.Angle = target.HitPos().Sub(t.WeaponPos()).Angle()

	if t.cooldown > 0 {
		return nil
	}
	t.cooldown = stats.Cooldown
	t.FireAge = 0
	return newProjectile(t.WeaponPos(), target, t)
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
