package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
	"github.com/Eren-Seyfi/kule-savunma/internal/sound"
)

// readInput, fare ve klavyeyi okuyup oyuncu eylemlerine çevirir.
// Önce ekrandaki düğmelere (ve kısayol tuşlarına) bakılır; bir düğme
// tıklamayı aldıysa harita o tıklamayı görmez.
func (g *Game) readInput() {
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		toggleFullscreen() // her ekranda çalışır
	}
	g.mouseX, g.mouseY = ebiten.CursorPosition()
	g.hoverTX, g.hoverTY = -1, -1
	if g.mouseY < hudTop {
		g.hoverTX, g.hoverTY = floorDiv(g.mouseX, TileSize), floorDiv(g.mouseY, TileSize)
	}

	leftClick := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	for _, b := range g.buttons() {
		if !b.enabled {
			continue
		}
		if (leftClick && b.contains(g.mouseX, g.mouseY)) || b.keyPressed() {
			g.play(sound.Click)
			b.action()
			return
		}
	}

	esc := inpututil.IsKeyJustPressed(ebiten.KeyEscape)
	switch g.screen {
	case screenPlaying:
		rightClick := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight)
		if rightClick {
			g.cancel()
		}
		if esc && g.itemShopOpen {
			g.itemShopOpen = false
		} else if esc && !g.cancel() {
			g.screen = screenPaused
		}
		switch {
		case !leftClick || g.mouseY >= hudTop:
		case g.aiming: // nişan alınırken tıklama eşyayı atar / askeri indirir
			g.aimClick(geom.Vec{X: float64(g.mouseX), Y: float64(g.mouseY)})
		case g.overBuildMenu(), g.overItemShop(), g.pickLootAt(g.mouseX, g.mouseY):
		case g.heroAt(g.mouseX, g.mouseY):
			g.selectHero()
		case g.heroSelected && g.heroCanGo(g.mouseX, g.mouseY):
			g.orderHero(geom.Vec{X: float64(g.mouseX), Y: float64(g.mouseY)})
		default:
			g.clickTile(g.hoverTX, g.hoverTY)
		}
	case screenPaused:
		if esc {
			g.screen = screenPlaying
		}
	case screenHelp, screenMapSelect, screenAchievements:
		if esc {
			g.screen = screenMenu
		}
	case screenSeedSelect:
		if esc {
			g.screen = screenMapSelect
		}
	case screenShop:
		if esc {
			g.screen = g.sys.shopBack
		}
	case screenPerks:
		if esc {
			g.screen = g.sys.perksBack
		}
	case screenSettings:
		if esc {
			g.closeSettings()
		}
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
