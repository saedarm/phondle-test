package main

import (
	"context"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type GameResult struct {
	Word          string    `bson:"word"`
	PlayedAt      time.Time `bson:"played_at"`
	Success       bool      `bson:"success"`
	TimeTaken     float64   `bson:"time_taken"`
	Attempts      int       `bson:"attempts"`
	PlayerID      string    `bson:"player_id"`
	Difficulty    string    `bson:"difficulty"`
	TimeRemaining float64   `bson:"time_remaining"`
}

func getMongoClient() (*mongo.Client, error) {
	uri := os.Getenv("MONGODB_URI")
	return mongo.Connect(context.TODO(), options.Client().ApplyURI(uri))
}

func saveGameResult(g *Game, success bool) error {
	client, err := getMongoClient()
	if err != nil {
		return err
	}
	defer client.Disconnect(context.TODO())

	coll := client.Database("phondle").Collection("results")

	res := GameResult{
		Word:          g.Word,
		PlayedAt:      time.Now(),
		Success:       success,
		TimeTaken:     (20*time.Second - g.Timer.Remaining()).Seconds(),
		Attempts:      g.Attempts,
		PlayerID:      os.Getenv("PLAYER_ID"),
		Difficulty:    g.Difficulty,
		TimeRemaining: g.Timer.Remaining().Seconds(),
	}

	_, err = coll.InsertOne(context.TODO(), bson.M{
		"word":           res.Word,
		"played_at":      res.PlayedAt,
		"success":        res.Success,
		"time_taken":     res.TimeTaken,
		"attempts":       res.Attempts,
		"player_id":      res.PlayerID,
		"difficulty":     res.Difficulty,
		"time_remaining": res.TimeRemaining,
	})
	return err
}
