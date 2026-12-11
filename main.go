// Kule Savunma: Ebitengine ile yazılmış küçük bir kule savunma oyunu.
package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/Eren-Seyfi/kule-savunma/internal/game"
)

func main() {
	ebiten.SetWindowSize(game.ScreenWidth*2, game.ScreenHeight*2)
	ebiten.SetWindowTitle("Kule Savunma - Deneme")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetTPS(game.TPS)

	if err := ebiten.RunGame(game.New()); err != nil {
		log.Fatal(err)
	}
}
