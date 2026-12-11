// Kule Savunma: Ebitengine ile yazılmış küçük bir kule savunma oyunu.
package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/Eren-Seyfi/kule-savunma/internal/assets"
	"github.com/Eren-Seyfi/kule-savunma/internal/game"
)

func main() {
	art, err := assets.Load()
	if err != nil {
		log.Fatal(err)
	}

	ebiten.SetWindowSize(game.ScreenWidth, game.ScreenHeight)
	ebiten.SetWindowTitle("Kule Savunma - Deneme")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetTPS(game.TPS)

	if err := ebiten.RunGame(game.New(art)); err != nil {
		log.Fatal(err)
	}
}
