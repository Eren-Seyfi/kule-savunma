package game

import (
	"fmt"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (g *Game) drawHUD(screen *ebiten.Image) {
	vector.FillRect(screen, 0, hudTop, ScreenWidth, ScreenHeight-hudTop, colHUD, false)

	stats := fmt.Sprintf("Altin: %d   Can: %d   Dalga: %d", g.money, g.lives, g.wave)
	ebitenutil.DebugPrintAt(screen, stats, 8, hudTop+2)
	ebitenutil.DebugPrintAt(screen, g.towerMenu(), 8, hudTop+16)

	if g.messageTimer > 0 {
		printCentered(screen, g.message, 8)
	}
	if g.gameOver {
		vector.FillRect(screen, 0, 0, ScreenWidth, hudTop, colOverlay, false)
		msg := fmt.Sprintf("OYUN BITTI - Dalga %d - Yeniden baslamak icin [R]", g.wave)
		printCentered(screen, msg, hudTop/2)
	}
}

// towerMenu, kule listesini towerSpecs ve towerHotkeys tablolarından üretir;
// yeni kule eklendiğinde HUD'a dokunmak gerekmez.
func (g *Game) towerMenu() string {
	var b strings.Builder
	for i, spec := range towerSpecs {
		kind := TowerKind(i)
		marker := " "
		if kind == g.selected {
			marker = ">"
		}
		fmt.Fprintf(&b, "%s[%s] %s (%d)  ", marker, towerHotkeys[kind].label, spec.Name, spec.Cost)
	}
	if !g.waveActive {
		b.WriteString(" [Bosluk] Dalgayi baslat")
	}
	return b.String()
}

func printCentered(screen *ebiten.Image, s string, y int) {
	ebitenutil.DebugPrintAt(screen, s, ScreenWidth/2-len(s)*debugCharW/2, y)
}
