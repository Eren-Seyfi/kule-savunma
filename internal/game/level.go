package game

import "github.com/Eren-Seyfi/kule-savunma/internal/geom"

// Düşmanların izlediği yolun köşe noktaları (ızgara koordinatı).
// Yolu değiştirmek için sadece bu listeyi düzenlemen yeterli.
// Köşeler arası her parça yatay ya da dikey olmalı.
var defaultPath = [][2]int{
	{-1, 2}, {4, 2}, {4, 7}, {9, 7}, {9, 2}, {14, 2}, {14, 8}, {20, 8},
}

// Yol karosunun hangi komşularına bağlandığı (bit maskesi). Çizim
// bu bilgiyle düz/köşe karoyu seçer.
const (
	LinkUp uint8 = 1 << iota
	LinkDown
	LinkLeft
	LinkRight
)

// Level, haritanın değişmeyen kısmı: yol ve üzerine kule konamayan kareler.
type Level struct {
	Waypoints []geom.Vec // piksel koordinatında yol noktaları
	pathTile  [GridW][GridH]bool
	links     [GridW][GridH]uint8
}

// NewLevel, köşe listesinden bir harita kurar.
func NewLevel(corners [][2]int) *Level {
	l := &Level{}
	for _, c := range corners {
		l.Waypoints = append(l.Waypoints, tileCenter(c[0], c[1]))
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
			l.link(x, y, x+dx, y+dy)
		}
	}
	return l
}

// link, yan yana iki yol karosunu birbirine bağlar. Harita dışındaki
// uç atlanır; böylece kenardan giren yol doğru yönde çizilir.
func (l *Level) link(x0, y0, x1, y1 int) {
	var out, in uint8
	switch {
	case x1 > x0:
		out, in = LinkRight, LinkLeft
	case x1 < x0:
		out, in = LinkLeft, LinkRight
	case y1 > y0:
		out, in = LinkDown, LinkUp
	default:
		out, in = LinkUp, LinkDown
	}
	if inBounds(x0, y0) {
		l.links[x0][y0] |= out
	}
	if inBounds(x1, y1) {
		l.links[x1][y1] |= in
	}
}

// Links, yol karosunun bağlantı maskesi (yol değilse 0).
func (l *Level) Links(tx, ty int) uint8 {
	if !inBounds(tx, ty) {
		return 0
	}
	return l.links[tx][ty]
}

// IsPath, karenin yol olup olmadığını söyler (harita dışı = false).
func (l *Level) IsPath(tx, ty int) bool {
	return inBounds(tx, ty) && l.pathTile[tx][ty]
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
