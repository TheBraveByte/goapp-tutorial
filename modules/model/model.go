package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type User struct {
	ID         bson.ObjectID `bson:"_id"`
	Name       string        `bson:"name"`
	Email      string        `bson:"email"`
	Age        int           `bson:"age"`
	Password   string        `bson:"password"`
	Occupation string        `bson:"occupation"`
	CreatedAt  time.Time     `bson:"created_at"`
	UpdatedAt  time.Time     `bson:"updated_at"`
}
