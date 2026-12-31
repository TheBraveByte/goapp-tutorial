package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	issuer   = "goapp"
	lifetime = 24 * time.Hour
)

type GoAppClaims struct {
	jwt.RegisteredClaims
	Email string `json:"email"`
}

type Tokens struct {
	key []byte
}

func NewTokens(key []byte) *Tokens {
	return &Tokens{key: key}
}

func (t *Tokens) Generate(userID, email string) (string, error) {
	now := time.Now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, GoAppClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(lifetime)),
		},
		Email: email,
	}).SignedString(t.key)
}

func (t *Tokens) Parse(token string) (*GoAppClaims, error) {
	claims := &GoAppClaims{}
	_, err := jwt.ParseWithClaims(token, claims,
		func(*jwt.Token) (any, error) { return t.key, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(issuer),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, err
	}
	return claims, nil
}
