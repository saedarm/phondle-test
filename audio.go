package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/mp3"
)

// sampleRate is declared once in game.go

func buildAudioURL(word string) string {
	first := word[0]
	subdir := string(first)
	return fmt.Sprintf("https://media.merriam-webster.com/audio/prons/en/us/mp3/%s/%s.mp3", subdir, word)
}

func (g *Game) PlayPronunciation(word string) error {
	if g.AudioContext == nil {
		g.AudioContext = audio.NewContext(sampleRate)
	}

	url := buildAudioURL(word)
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	stream, err := mp3.DecodeWithoutResampling(bytes.NewReader(data))
	if err != nil {
		return err
	}

	if g.AudioPlayer != nil {
		g.AudioPlayer.Close()
	}

	player, err := audio.NewPlayer(g.AudioContext, stream)
	if err != nil {
		return err
	}
	g.AudioPlayer = player
	g.AudioPlayer.Play()
	return nil
}
