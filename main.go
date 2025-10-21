package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using defaults or system env")
	}

	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Phondle 🎧")

	menu := &Menu{}
	if err := ebiten.RunGame(menu); err != nil {
		log.Fatalf("Game exited with error: %v", err)
	}
}
