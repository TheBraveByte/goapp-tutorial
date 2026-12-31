package encrypt

import (
	"errors"
	"strings"
	"testing"
)

func TestHashAndVerify(t *testing.T) {
	hash, err := Hash("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := Verify("correct horse", hash); !ok || err != nil {
		t.Errorf("right password: got %v, %v", ok, err)
	}
	if ok, err := Verify("wrong horse", hash); ok || err != nil {
		t.Errorf("wrong password: got %v, %v", ok, err)
	}
	if ok, err := Verify("correct horse", "not a hash"); ok || err == nil {
		t.Errorf("broken hash: got %v, %v", ok, err)
	}
}

func TestHashTooLong(t *testing.T) {
	if _, err := Hash(strings.Repeat("a", 73)); !errors.Is(err, ErrTooLong) {
		t.Errorf("got %v, want ErrTooLong", err)
	}
}
