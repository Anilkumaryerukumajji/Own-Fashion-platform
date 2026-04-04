package service

import (
	"crypto/sha256"
	"fmt"
)

func hashToken(raw string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(raw)))
}