package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

func (g *Game) DrawMainMenu(screen *ebiten.Image) {
	// Draw Start button
	ebitenutil.DrawRect(screen, 50, 100, 200, 50, color.RGBA{50, 200, 50, 255})
	ebitenutil.DebugPrintAt(screen, "Start", 120, 130)

	// Draw Quit button
	ebitenutil.DrawRect(screen, 50, 200, 200, 50, color.RGBA{200, 50, 50, 255})
	ebitenutil.DebugPrintAt(screen, "Quit", 120, 230)
}
