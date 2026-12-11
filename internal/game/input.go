package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// hotkey, bir tuş ve HUD'da gösterilecek etiketi.
// (ebiten.Key1.String() "Digit1" döndürdüğü için etiketi ayrı tutuyoruz.)
type hotkey struct {
	key   ebiten.Key
	label string
}

// Her kule türünü seçen tuş. HUD da bu tablodan okur.
var towerHotkeys = [towerKindCount]hotkey{
	TowerArrow:  {ebiten.Key1, "1"},
	TowerCannon: {ebiten.Key2, "2"},
}

// readInput, girdiyi okuyup oyun eylemlerine çevirir. Oyun mantığı
// doğrudan tuşlara bakmaz; böylece eylemler testte çağrılabilir.
func (g *Game) readInput() {
	if g.gameOver {
		if inpututil.IsKeyJustPressed(ebiten.KeyR) {
			g.reset()
		}
		return
	}

	mx, my := ebiten.CursorPosition()
	g.hoverTX, g.hoverTY = floorDiv(mx, TileSize), floorDiv(my, TileSize)

	for kind, hk := range towerHotkeys {
		if inpututil.IsKeyJustPressed(hk.key) {
			g.selected = TowerKind(kind)
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		g.startWave()
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		g.tryBuild(g.hoverTX, g.hoverTY)
	}
}

// floorDiv, negatif sayılarda da aşağı yuvarlar (-1/32 = -1, 0 değil).
// Böylece imleç harita solundayken 0. kare seçilmiş sayılmaz.
func floorDiv(a, b int) int {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}
