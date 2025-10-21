package main

import (
	"fmt"
	"image/color"
	"math/rand"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text"
	"go.mongodb.org/mongo-driver/mongo"
)

const sampleRate = 44100

type Game struct {
	Word         string
	Typed        string
	Difficulty   string
	Timer        *Timer
	Attempts     int
	MongoClient  *mongo.Client
	AudioContext *audio.Context
	AudioPlayer  *audio.Player
}

func NewGame(diff string) *Game {
	rand.Seed(time.Now().UnixNano())
	word := getWord(diff)

	g := &Game{
		Word:       word,
		Difficulty: diff,
		Timer:      NewTimer(20 * time.Second),
	}
	g.AudioContext = audio.NewContext(sampleRate)
	return g
}

func (g *Game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return &Menu{}
	}

	g.Timer.Update()

	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		_ = g.PlayPronunciation(g.Word)
	}

	for _, r := range ebiten.AppendInputChars(nil) {
		if r == '\n' {
			g.Attempts++
			if strings.EqualFold(g.Typed, g.Word) {
				_ = saveGameResult(g, true)
				g.Word = getWord(g.Difficulty)
				g.Timer.Reset()
				g.Typed = ""
			} else {
				g.Typed = ""
			}
		} else {
			g.Typed += string(r)
		}
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) && len(g.Typed) > 0 {
		g.Typed = g.Typed[:len(g.Typed)-1]
	}

	if g.Timer.IsExpired() {
		_ = saveGameResult(g, false)
		g.Word = getWord(g.Difficulty)
		g.Timer.Reset()
		g.Typed = ""
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	remaining := int(g.Timer.Remaining().Seconds())
	text.Draw(screen, fmt.Sprintf("Time: %d", remaining), arcadeFont, 50, 50, color.White)
	text.Draw(screen, fmt.Sprintf("Word length: %d", len(g.Word)), arcadeFont, 50, 100, color.White)
	text.Draw(screen, fmt.Sprintf("Guess: %s", g.Typed), arcadeFont, 50, 150, color.White)
	text.Draw(screen, "Press [SPACE] to replay  |  [ESC] to quit", arcadeFont, 50, 400, color.White)
}

func (g *Game) Layout(outW, outH int) (int, int) { return 640, 480 }
