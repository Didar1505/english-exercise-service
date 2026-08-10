package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/Didar1505/english-exercise-service/internal/exercise"
	"github.com/Didar1505/english-exercise-service/pkg/mongodb"
	"github.com/lpernett/godotenv"
)

func main() {
	ctx := context.Background()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	mongoURI := os.Getenv("MONGODB_URI")
	if mongoURI == "" {
		log.Fatal("MONGODB_URI is required")
	}

	databaseName := os.Getenv("MONGODB_DATABASE")
	if databaseName == "" {
		log.Fatal("MONGODB_DATABASE is required")
	}

	client, err := mongodb.Connect(ctx, mongoURI)
	if err != nil {
		log.Fatalf("mongodb connection failed: %v", err)
	}

	defer func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := client.Disconnect(closeCtx); err != nil {
			log.Printf("mongodb disconnect failed: %v", err)
		}
	}()

	db := client.Database(databaseName)

	log.Printf("connected to mongodb database: %s", db.Name())

	repository := exercise.NewRepository(db)

	ex := exercise.NewExercise(
		exercise.FillBlankContent{
			Sentence: "I ___ coffee every morning.",
			Answers:  []string{"drink"},
		},
		1,
		[]string{"grammar", "present-simple"},
	)

	if err := repository.Create(ctx, &ex); err != nil {
		log.Fatalf("create exercise: %v", err)
	}

	log.Printf("created exercise with ID: %s", ex.ID.Hex())
}
