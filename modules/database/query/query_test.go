package query

import (
	"errors"
	"os"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/TheBraveByte/goapp-tutorial/driver"
	"github.com/TheBraveByte/goapp-tutorial/modules/database"
	"github.com/TheBraveByte/goapp-tutorial/modules/model"
)

func TestUsers(t *testing.T) {
	uri := os.Getenv("MONGODB_TEST_URI")
	if uri == "" {
		t.Skip("MONGODB_TEST_URI is not set")
	}
	ctx := t.Context()
	client, err := driver.Connection(ctx, uri)
	if err != nil {
		t.Fatal(err)
	}
	db := client.Database("go_app_test_" + bson.NewObjectID().Hex())
	defer func() {
		if err := errors.Join(db.Drop(ctx), client.Disconnect(ctx)); err != nil {
			t.Error(err)
		}
	}()

	repo, err := NewGoAppDB(ctx, db)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := repo.FindUser(ctx, "ada@example.com"); !errors.Is(err, database.ErrUserNotFound) {
		t.Errorf("before sign-up: got %v, want ErrUserNotFound", err)
	}

	user := &model.User{ID: bson.NewObjectID(), Name: "Ada", Email: "ada@example.com"}
	if err := repo.InsertUser(ctx, user); err != nil {
		t.Fatal(err)
	}
	found, err := repo.FindUser(ctx, user.Email)
	if err != nil {
		t.Fatal(err)
	}
	if found.ID != user.ID || found.Name != user.Name {
		t.Errorf("got %+v, want %+v", found, user)
	}

	again := &model.User{ID: bson.NewObjectID(), Email: user.Email}
	if err := repo.InsertUser(ctx, again); !errors.Is(err, database.ErrUserExists) {
		t.Errorf("same email: got %v, want ErrUserExists", err)
	}
}
