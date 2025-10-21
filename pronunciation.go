package main

import (
	"bytes"
	"log"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/mp3"
)

// moved to game.go

// audioCache is a global cache of decoded audio files
var audioCache = make(map[string]*audio.Player)

// PlayWord plays the pronunciation for the given word
func (g *Game) PlayWord(word string) {
	// Try to get from cache first
	if player, ok := audioCache[word]; ok {
		player.Rewind()
		player.Play()
		return
	}

	// Load audio file
	audioPath := filepath.Join("audio", word+".mp3")
	data, err := os.ReadFile(audioPath)
	if err != nil {
		log.Printf("Failed to read audio file: %v", err)
		return
	}

	// Create context if needed
	if g.AudioContext == nil {
		g.AudioContext = audio.NewContext(sampleRate)
	}

	d, err := mp3.Decode(g.AudioContext, bytes.NewReader(data))
	if err != nil {
		log.Printf("Failed to decode audio: %v", err)
		return
	}

	player, err := audio.NewPlayer(g.AudioContext, d)
	if err != nil {
		log.Printf("Failed to create audio player: %v", err)
		return
	}

	audioCache[word] = player
	player.Play()
}

// Cleanup releases audio resources
func (g *Game) CleanupAudio() {
	for _, player := range audioCache {
		if player != nil {
			player.Close()
		}
	}
}
