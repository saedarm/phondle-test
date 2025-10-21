package main

type GameState int

const (
	MainMenu GameState = iota
	Playing
	RoundOver
	ViewingStats
)

// Move this struct definition to database.go where it's also being used
