package encrypt

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

// ErrTooLong is returned for a password over bcrypt's limit of 72 bytes.
var ErrTooLong = bcrypt.ErrPasswordTooLong

func Hash(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

// Verify reports whether the password matches. An error means the hash itself is unusable.
func Verify(password, hash string) (bool, error) {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return false, nil
	}
	return err == nil, err
}
