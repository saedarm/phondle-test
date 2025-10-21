package main

import (
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text"
)

type Menu struct{}

func (m *Menu) Error() string {
	return "switching to menu"
}

var selectedDifficulty string

func (m *Menu) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.Key1) {
		selectedDifficulty = "easy"
		return switchToGame()
	}
	if inpututil.IsKeyJustPressed(ebiten.Key2) {
		selectedDifficulty = "medium"
		return switchToGame()
	}
	if inpututil.IsKeyJustPressed(ebiten.Key3) {
		selectedDifficulty = "hard"
		return switchToGame()
	}
	if inpututil.IsKeyJustPressed(ebiten.Key4) {
		selectedDifficulty = "obscure"
		return switchToGame()
	}
	return nil
}

func switchToGame() error {
	game := NewGame(selectedDifficulty)
	log.Printf("Starting Phondle in %s mode", selectedDifficulty)
	ebiten.SetWindowTitle("Phondle 🎧 - " + selectedDifficulty)
	return ebiten.RunGame(game)
}

func (m *Menu) Draw(screen *ebiten.Image) {
	text.Draw(screen, "🎧 PHONDLE 🎧", arcadeFont, 200, 100, color.White)
	text.Draw(screen, "Press 1: Easy", arcadeFont, 200, 200, color.White)
	text.Draw(screen, "Press 2: Medium", arcadeFont, 200, 230, color.White)
	text.Draw(screen, "Press 3: Hard", arcadeFont, 200, 260, color.White)
	text.Draw(screen, "Press 4: Obscure", arcadeFont, 200, 290, color.White)
}

func (m *Menu) Layout(outsideWidth, outsideHeight int) (int, int) {
	return 640, 480
}
