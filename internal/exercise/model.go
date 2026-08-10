package exercise

import (
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type ExerciseType string

const (
	ExerciseTypeMultipleChoice ExerciseType = "multiple_choice"
	ExerciseTypeFillBlank      ExerciseType = "fill_blank"
)

type Exercise struct {
	ID         bson.ObjectID   `bson:"_id,omitempty"`
	Type       string          `bson:"type"`
	Difficulty int             `bson:"difficulty"`
	Tags       []string        `bson:"tags,omitempty"`
	Content    ExerciseContent `bson:"content"`
	CreatedAt  time.Time       `bson:"created_at"`
}

func NewExercise(
	content ExerciseContent,
	difficulty int,
	tags []string,
) Exercise {
	return Exercise{
		Type:       content.ExerciseType(),
		Difficulty: difficulty,
		Tags:       tags,
		Content:    content,
		CreatedAt:  time.Now(),
	}
}

func (e *Exercise) UnmarshalBSON(data []byte) error {
	var raw struct {
		ID         bson.ObjectID `bson:"_id"`
		Type       string        `bson:"type"`
		Difficulty int           `bson:"difficulty"`
		Tags       []string      `bson:"tags"`
		Content    bson.Raw      `bson:"content"`
		CreatedAt  time.Time     `bson:"created_at"`
	}

	if err := bson.Unmarshal(data, &raw); err != nil {
		return err
	}

	e.ID = raw.ID
	e.Type = raw.Type
	e.Difficulty = raw.Difficulty
	e.Tags = raw.Tags
	e.CreatedAt = raw.CreatedAt

	switch e.Type {
	case "multiple_choice":
		var content MultipleChoiceContent

		if err := bson.Unmarshal(raw.Content, &content); err != nil {
			return err
		}

		e.Content = content

	case "fill_blank":
		var content FillBlankContent

		if err := bson.Unmarshal(raw.Content, &content); err != nil {
			return err
		}

		e.Content = content

	case "word_order":
		var content WordOrderContent

		if err := bson.Unmarshal(raw.Content, &content); err != nil {
			return err
		}

		e.Content = content

	case "matching":
		var content MatchingContent

		if err := bson.Unmarshal(raw.Content, &content); err != nil {
			return err
		}

		e.Content = content

	default:
		return fmt.Errorf("unknown exercise type: %q", e.Type)
	}

	return nil
}
