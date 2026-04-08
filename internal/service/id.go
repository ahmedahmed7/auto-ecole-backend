package service

import (
	"crypto/rand"
	"fmt"
)

func newID() string {
	b := make([]byte, 8)
	rand.Read(b) //nolint:errcheck — crypto/rand.Read never errors
	return fmt.Sprintf("%x", b)
}
