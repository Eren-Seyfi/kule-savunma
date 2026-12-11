package game

import (
	"math/rand/v2"

	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
)

// Düşmanların izlediği yolun köşe noktaları (ızgara koordinatı).
// Yolu değiştirmek için sadece bu listeyi düzenlemen yeterli.
// Köşeler arası her parça yatay ya da dikey olmalı.
var defaultPath = [][2]int{
	{-1, 2}, {4, 2}, {4, 7}, {9, 7}, {9, 2}, {14, 2}, {14, 8}, {20, 8},
}

// decorSeed: süslemelerin yerleşimi bu tohumla üretilir; her oyunda
// harita aynı görünür. Değiştirirsen farklı bir orman çıkar.
const decorSeed = 7

// DecorKind, haritadaki süsleme türü.
type DecorKind int

const (
	DecorTuft       DecorKind = iota // ot tutamı: sadece süs
	DecorTree                        // ağaç: kule kurulamaz
	DecorAutumnTree                  // sonbahar ağacı: kule kurulamaz
	DecorRock                        // kaya: kule kurulamaz
)

// Blocks, bu süsleme karoyu kule kurmaya kapatır mı?
func (k DecorKind) Blocks() bool { return k != DecorTuft }

// Decor, bir karodaki süsleme. Variant, aynı türün farklı çizimlerini seçer.
type Decor struct {
	Kind    DecorKind
	TX, TY  int
	Variant int
}

// Level, haritanın değişmeyen kısmı: yol, süslemeler ve kurulamayan kareler.
type Level struct {
	Waypoints  []geom.Vec // piksel koordinatında yol noktaları
	PathLength float64    // yolun toplam uzunluğu (piksel)
	Decor      []Decor

	pathTile [GridW][GridH]bool
	blocked  [GridW][GridH]bool // süsleme yüzünden kurulamayan kareler
}

// NewLevel, köşe listesinden süslemesiz bir harita kurar.
func NewLevel(corners [][2]int) *Level {
	l := &Level{}
	for i, c := range corners {
		wp := tileCenter(c[0], c[1])
		if i > 0 {
			l.PathLength += wp.Dist(l.Waypoints[i-1])
		}
		l.Waypoints = append(l.Waypoints, wp)
	}
	// Köşeler arasındaki tüm kareleri "yol" olarak işaretle.
	for i := 0; i+1 < len(corners); i++ {
		a, b := corners[i], corners[i+1]
		dx, dy := sign(b[0]-a[0]), sign(b[1]-a[1])
		for x, y := a[0], a[1]; ; x, y = x+dx, y+dy {
			if inBounds(x, y) {
				l.pathTile[x][y] = true
			}
			if x == b[0] && y == b[1] {
				break
			}
		}
	}
	return l
}

// Decorate, haritaya ağaç, kaya ve ot serper. Engelleyen süslemeler
// yola komşu karolara konmaz: oralar kule kurmak için en değerli yerler.
func (l *Level) Decorate(seed uint64) {
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	for x := range GridW {
		for y := range GridH {
			if l.pathTile[x][y] {
				continue
			}
			r := rng.Float64()
			variant := rng.IntN(4)
			var kind DecorKind
			switch {
			case !l.nearPath(x, y) && r < 0.14:
				kind = DecorTree
			case !l.nearPath(x, y) && r < 0.20:
				kind = DecorAutumnTree
			case !l.nearPath(x, y) && r < 0.25:
				kind = DecorRock
			case r > 0.85:
				kind, variant = DecorTuft, variant%2
			default:
				continue
			}
			l.Decor = append(l.Decor, Decor{Kind: kind, TX: x, TY: y, Variant: variant})
			if kind.Blocks() {
				l.blocked[x][y] = true
			}
		}
	}
}

// nearPath, karo bir yol karosuna (çapraz dahil) komşu mu?
func (l *Level) nearPath(tx, ty int) bool {
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			if l.IsPath(tx+dx, ty+dy) {
				return true
			}
		}
	}
	return false
}

// IsPath, karenin yol olup olmadığını söyler (harita dışı = false).
func (l *Level) IsPath(tx, ty int) bool {
	return inBounds(tx, ty) && l.pathTile[tx][ty]
}

// IsBlocked, karoda kurmayı engelleyen bir süsleme var mı?
func (l *Level) IsBlocked(tx, ty int) bool {
	return inBounds(tx, ty) && l.blocked[tx][ty]
}

func inBounds(tx, ty int) bool {
	return tx >= 0 && tx < GridW && ty >= 0 && ty < GridH
}

func tileCenter(tx, ty int) geom.Vec {
	return geom.Vec{
		X: float64(tx*TileSize + TileSize/2),
		Y: float64(ty*TileSize + TileSize/2),
	}
}

func sign(v int) int {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	}
	return 0
}
