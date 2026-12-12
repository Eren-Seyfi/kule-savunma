package game

import (
	"math/rand/v2"

	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
)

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

// Route, düşmanların izleyebileceği bir yol: girişten çıkışa.
type Route struct {
	Waypoints []geom.Vec // piksel koordinatında köşe noktaları
	Length    float64    // toplam uzunluk (piksel)
}

func newRoute(corners [][2]int) Route {
	var r Route
	for i, c := range corners {
		wp := tileCenter(c[0], c[1])
		if i > 0 {
			r.Length += wp.Dist(r.Waypoints[i-1])
		}
		r.Waypoints = append(r.Waypoints, wp)
	}
	return r
}

// Level, haritanın değişmeyen kısmı: yollar, süslemeler ve kurulamayan kareler.
type Level struct {
	// Routes, haritanın rotaları; ilki ana yoldur. Birden fazla giriş ya
	// da çıkışı olan haritada birden fazla rota vardır.
	Routes []Route
	// Waypoints ve PathLength, ana yolun (Routes[0]) kısayolları.
	Waypoints  []geom.Vec
	PathLength float64
	Decor      []Decor

	pathTile [GridW][GridH]bool
	blocked  [GridW][GridH]bool // süsleme yüzünden kurulamayan kareler
}

// NewLevel, köşe listelerinden (rotalardan) süslemesiz bir harita kurar;
// ilk rota ana yoldur.
func NewLevel(routes ...[][2]int) *Level {
	l := &Level{}
	for _, corners := range routes {
		l.Routes = append(l.Routes, newRoute(corners))
		// Köşeler arasındaki tüm kareleri "yol" olarak işaretle.
		for _, c := range expandPath(corners) {
			if inBounds(c[0], c[1]) {
				l.pathTile[c[0]][c[1]] = true
			}
		}
	}
	l.Waypoints, l.PathLength = l.Routes[0].Waypoints, l.Routes[0].Length
	return l
}

// Decorate, haritaya temaya göre ağaç, kaya ve ot serper. Aynı tohum hep
// aynı yerleşimi verir. Engelleyen süslemeler yola komşu karolara
// konmaz: oralar kule kurmak için en değerli yerler.
func (l *Level) Decorate(seed uint64, th Theme) {
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	for x := range GridW {
		for y := range GridH {
			if l.pathTile[x][y] {
				continue
			}
			r := rng.Float64()
			variant := rng.IntN(4)
			var kind DecorKind
			free := !l.nearPath(x, y)
			switch {
			case free && r < th.Tree:
				kind = DecorTree
			case free && r < th.Tree+th.Autumn:
				kind = DecorAutumnTree
			case free && r < th.Tree+th.Autumn+th.Rock:
				kind = DecorRock
			case r > 1-th.Tuft:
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
