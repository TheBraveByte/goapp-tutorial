package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var key = []byte("0123456789abcdef0123456789abcdef")

func TestGenerateAndParse(t *testing.T) {
	tokens := NewTokens(key)
	token, err := tokens.Generate("42", "ada@example.com")
	if err != nil {
		t.Fatal(err)
	}
	claims, err := tokens.Parse(token)
	if err != nil {
		t.Fatal(err)
	}
	if claims.Subject != "42" || claims.Email != "ada@example.com" {
		t.Errorf("got %q and %q", claims.Subject, claims.Email)
	}
}

func TestParseRejects(t *testing.T) {
	sign := func(method jwt.SigningMethod, key any, claims jwt.RegisteredClaims) string {
		token, err := jwt.NewWithClaims(method, claims).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	later := jwt.NewNumericDate(time.Now().Add(time.Hour))
	earlier := jwt.NewNumericDate(time.Now().Add(-time.Hour))

	tests := map[string]string{
		"garbage":       "not.a.token",
		"another key":   sign(jwt.SigningMethodHS256, []byte("another key"), jwt.RegisteredClaims{Issuer: issuer, ExpiresAt: later}),
		"expired":       sign(jwt.SigningMethodHS256, key, jwt.RegisteredClaims{Issuer: issuer, ExpiresAt: earlier}),
		"no expiry":     sign(jwt.SigningMethodHS256, key, jwt.RegisteredClaims{Issuer: issuer}),
		"other issuer":  sign(jwt.SigningMethodHS256, key, jwt.RegisteredClaims{Issuer: "other", ExpiresAt: later}),
		"not signed":    sign(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, jwt.RegisteredClaims{Issuer: issuer, ExpiresAt: later}),
		"other method":  sign(jwt.SigningMethodHS512, key, jwt.RegisteredClaims{Issuer: issuer, ExpiresAt: later}),
		"an empty text": "",
	}
	for name, token := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := NewTokens(key).Parse(token); err == nil {
				t.Error("the token was accepted")
			}
		})
	}
}
