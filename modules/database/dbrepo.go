package database

import (
	"context"
	"errors"

	"github.com/TheBraveByte/goapp-tutorial/modules/model"
)

var (
	ErrUserExists   = errors.New("user already exists")
	ErrUserNotFound = errors.New("user not found")
)

type DBRepo interface {
	InsertUser(ctx context.Context, user *model.User) error
	FindUser(ctx context.Context, email string) (*model.User, error)
}
