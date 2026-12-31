package query

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/TheBraveByte/goapp-tutorial/modules/database"
	"github.com/TheBraveByte/goapp-tutorial/modules/model"
)

type GoAppDB struct {
	users *mongo.Collection
}

var _ database.DBRepo = (*GoAppDB)(nil)

// NewGoAppDB creates the unique index on email, so two sign-ups at the same moment can't share an address.
func NewGoAppDB(ctx context.Context, db *mongo.Database) (*GoAppDB, error) {
	users := db.Collection("user")
	_, err := users.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		return nil, fmt.Errorf("create email index: %w", err)
	}
	return &GoAppDB{users: users}, nil
}

func (g *GoAppDB) InsertUser(ctx context.Context, user *model.User) error {
	_, err := g.users.InsertOne(ctx, user)
	if mongo.IsDuplicateKeyError(err) {
		return database.ErrUserExists
	}
	return err
}

func (g *GoAppDB) FindUser(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	err := g.users.FindOne(ctx, bson.D{{Key: "email", Value: email}}).Decode(&user)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, database.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}
