package notes

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

//Repo -> data access layer

type Repo struct {
	coll *mongo.Collection
}

func NewRepo(db *mongo.Database) *Repo {
	return &Repo{
		coll: db.Collection("notes_db"),
	}
}

func (r *Repo) Create(ctx context.Context, note Note) (Note, error) {
	opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err := r.coll.InsertOne(opCtx, note)

	if err != nil {
		return Note{}, fmt.Errorf("Insert note failed")
	}
	return note, nil
}

func (r *Repo) List(ctx context.Context) ([]Note, error) {
	opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	filter := bson.M{} //match all docs
	//Find returs a cursor(like a iterator) -> over matching elements
	cursor, err := r.coll.Find(opCtx, filter)
	if err != nil {
		return nil, fmt.Errorf("find notes failed: %w", err)
	}
	// cursor must be closed after use
	//avoid any kinds of leaks
	defer cursor.Close(opCtx)

	var notes []Note

	if err := cursor.All(opCtx, &notes); err != nil {
		return nil, fmt.Errorf("Decode notes failed: %w", err)
	}

	return notes, nil
}

func (r *Repo) GetByID(ctx context.Context, id bson.ObjectID) (Note, error) {
	opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	filter := bson.M{"_id": id}

	var note Note

	err := r.coll.FindOne(opCtx, filter, options.FindOne()).Decode(&note)
	if err != nil {
		return Note{}, fmt.Errorf("Find note by id failed: %w", err)
	}
	return note, nil
}

func (r *Repo) UpdateByID(ctx context.Context, id bson.ObjectID, req UpdateNoteRequest) (Note, error) {
	opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	filter := bson.M{"_id": id}
	update := bson.M{
		"$set": bson.M{
			"title":     req.Title,
			"content":   req.Content,
			"pinned":    req.Pinned,
			"updatedAt": time.Now().UTC(),
		},
	}

	//------------------------------------
	var updated Note
	opts := options.FindOneAndUpdate().
		SetReturnDocument(options.After)

	err := r.coll.FindOneAndUpdate(
		opCtx,
		filter,
		update,
		opts,
	).Decode(&updated)
	//---------------------------------------
	if err != nil {
		return Note{}, fmt.Errorf("Update note failed: %w", err)
	}
	return updated, nil
}

func (r *Repo) DeleteByID(ctx context.Context, id bson.ObjectID) (bool, error) {
	opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	filter := bson.M{"_id": id}
	res, err := r.coll.DeleteOne(opCtx, filter)
	if err != nil {
		return false, fmt.Errorf("Failed tp delete the given note: %w", err)
	}

	if res.DeletedCount == 0 {
		return false, nil
	}
	return true, nil
}
