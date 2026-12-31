package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/TheBraveByte/goapp-tutorial/handlers"
	"github.com/TheBraveByte/goapp-tutorial/modules/auth"
	"github.com/TheBraveByte/goapp-tutorial/modules/database"
	"github.com/TheBraveByte/goapp-tutorial/modules/model"
)

type memoryDB struct {
	users map[string]*model.User
	err   error
}

func (m *memoryDB) InsertUser(_ context.Context, user *model.User) error {
	if m.err != nil {
		return m.err
	}
	if _, ok := m.users[user.Email]; ok {
		return database.ErrUserExists
	}
	m.users[user.Email] = user
	return nil
}

func (m *memoryDB) FindUser(_ context.Context, email string) (*model.User, error) {
	if m.err != nil {
		return nil, m.err
	}
	user, ok := m.users[email]
	if !ok {
		return nil, database.ErrUserNotFound
	}
	return user, nil
}

func newApp(t *testing.T) (*memoryDB, func(method, path, body, token string) (int, map[string]string)) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db := &memoryDB{users: map[string]*model.User{}}
	router := gin.New()
	Routes(router, handlers.NewGoApp(db, auth.NewTokens([]byte("0123456789abcdef0123456789abcdef"))))

	return db, func(method, path, body, token string) (int, map[string]string) {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		var got map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("%s %s: %v in %q", method, path, err, rec.Body)
		}
		return rec.Code, got
	}
}

const ada = `{"name":"Ada","email":"Ada@example.com","password":"correct horse"}`

func TestSignUpSignInDashboard(t *testing.T) {
	db, send := newApp(t)

	if status, _ := send(http.MethodPost, "/sign-up", ada, ""); status != http.StatusCreated {
		t.Fatalf("sign-up: got %d", status)
	}
	if stored := db.users["ada@example.com"]; stored == nil || stored.Password == "correct horse" {
		t.Fatalf("stored user: %+v", stored)
	}

	status, body := send(http.MethodPost, "/sign-in", `{"email":"ada@example.com","password":"correct horse"}`, "")
	if status != http.StatusOK || body["token"] == "" {
		t.Fatalf("sign-in: got %d, %v", status, body)
	}

	status, body = send(http.MethodGet, "/auth/dashboard", "", body["token"])
	if status != http.StatusOK || body["email"] != "ada@example.com" {
		t.Errorf("dashboard: got %d, %v", status, body)
	}
}

func TestRefusals(t *testing.T) {
	_, send := newApp(t)
	send(http.MethodPost, "/sign-up", ada, "")

	tests := []struct {
		name, method, path, body, token string
		want                            int
	}{
		{"same email in other case", http.MethodPost, "/sign-up", strings.ToLower(ada), "", http.StatusConflict},
		{"broken JSON", http.MethodPost, "/sign-up", "{", "", http.StatusBadRequest},
		{"invalid email", http.MethodPost, "/sign-up", `{"name":"Bo","email":"bo","password":"long enough"}`, "", http.StatusBadRequest},
		{"short password", http.MethodPost, "/sign-up", `{"name":"Bo","email":"bo@example.com","password":"short"}`, "", http.StatusBadRequest},
		{"password over 72 bytes", http.MethodPost, "/sign-up", `{"name":"Bo","email":"bo@example.com","password":"` + strings.Repeat("a", 73) + `"}`, "", http.StatusBadRequest},
		{"wrong password", http.MethodPost, "/sign-in", `{"email":"ada@example.com","password":"wrong horse"}`, "", http.StatusUnauthorized},
		{"unknown email", http.MethodPost, "/sign-in", `{"email":"bo@example.com","password":"wrong horse"}`, "", http.StatusUnauthorized},
		{"no token", http.MethodGet, "/auth/dashboard", "", "", http.StatusUnauthorized},
		{"bad token", http.MethodGet, "/auth/dashboard", "", "not.a.token", http.StatusUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if status, body := send(tt.method, tt.path, tt.body, tt.token); status != tt.want {
				t.Errorf("got %d, %v, want %d", status, body, tt.want)
			}
		})
	}
}

func TestDatabaseErrorStaysPrivate(t *testing.T) {
	db, send := newApp(t)
	db.err = errors.New("no reachable servers at 10.0.0.1")

	for path, body := range map[string]string{
		"/sign-up": ada,
		"/sign-in": `{"email":"ada@example.com","password":"correct horse"}`,
	} {
		status, got := send(http.MethodPost, path, body, "")
		if status != http.StatusInternalServerError || strings.Contains(got["message"], "10.0.0.1") {
			t.Errorf("%s: got %d, %v", path, status, got)
		}
	}
}
