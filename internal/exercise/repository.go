package exercise

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Repository struct {
	collection *mongo.Collection
}

func NewRepository(db *mongo.Database) *Repository {
	return &Repository{
		collection: db.Collection("exercises"),
	}
}

func (r *Repository) GetByID(
	ctx context.Context,
	id bson.ObjectID,
) (*Exercise, error) {
	var exercise Exercise

	err := r.collection.FindOne(
		ctx,
		bson.M{
			"_id": id,
		},
	).Decode(&exercise)

	if err != nil {
		return nil, err
	}

	return &exercise, nil
}

func (r *Repository) FindFillBlankByDifficulty(
	ctx context.Context,
	minDifficulty int,
	tag string,
) ([]Exercise, error) {
	filter := bson.M{
		"type": "fill_blank",
		"difficulty": bson.M{
			"$gte": minDifficulty,
		},
		"tags": tag,
	}

	cursor, err := r.collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var exercises []Exercise

	if err := cursor.All(ctx, &exercises); err != nil {
		return nil, err
	}

	return exercises, nil
}

func (r *Repository) Create(
	ctx context.Context,
	ex *Exercise,
) error {
	result, err := r.collection.InsertOne(ctx, ex)
	if err != nil {
		return err
	}

	id, ok := result.InsertedID.(bson.ObjectID)
	if !ok {
		return fmt.Errorf("unexpected inserted ID type: %T", result.InsertedID)
	}

	ex.ID = id

	return nil
}
