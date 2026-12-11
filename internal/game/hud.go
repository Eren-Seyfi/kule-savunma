package game

import (
	"fmt"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// ebitenutil.DebugPrint yazıları 1280 genişlikte çok küçük kalıyor.
// Yazıları yarı çözünürlüklü bir katmana yazıp 2 kat büyütüyoruz.
const (
	uiScale    = 2
	uiW, uiH   = ScreenWidth / uiScale, ScreenHeight / uiScale
	uiHUDTop   = hudTop / uiScale
	debugCharW = 6 // DebugPrint karakter genişliği (piksel)
)

func (g *Game) drawHUD(screen *ebiten.Image) {
	vector.FillRect(screen, 0, hudTop, ScreenWidth, hudHeight, colHUD, false)
	if g.gameOver {
		vector.FillRect(screen, 0, 0, ScreenWidth, hudTop, colOverlay, false)
	}

	ui := g.ui()
	ui.Clear()

	stats := fmt.Sprintf("Altin: %d   Can: %d   Dalga: %d", g.money, g.lives, g.wave)
	ebitenutil.DebugPrintAt(ui, stats, 6, uiHUDTop)
	ebitenutil.DebugPrintAt(ui, g.towerMenu(), 6, uiHUDTop+15)

	if g.messageTimer > 0 {
		printCentered(ui, g.message, 6)
	}
	if g.gameOver {
		msg := fmt.Sprintf("OYUN BITTI - Dalga %d - Yeniden baslamak icin [R]", g.wave)
		printCentered(ui, msg, uiHUDTop/2)
	}

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(uiScale, uiScale)
	screen.DrawImage(ui, op)
}

// ui, yazı katmanını ilk kullanımda oluşturur (her karede yeni görüntü
// oluşturmak GPU belleğini boşa harcar).
func (g *Game) ui() *ebiten.Image {
	if g.uiLayer == nil {
		g.uiLayer = ebiten.NewImage(uiW, uiH)
	}
	return g.uiLayer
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

func printCentered(dst *ebiten.Image, s string, y int) {
	ebitenutil.DebugPrintAt(dst, s, uiW/2-len(s)*debugCharW/2, y)
}
