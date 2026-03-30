package core

import (
	"crypto/rand"
	"fmt"
	"strings"
)

const alphaNum = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func NewID(prefix string) string {
	return fmt.Sprintf("%s_%s", strings.TrimSpace(prefix), randomToken(12))
}

func randomToken(length int) string {
	if length <= 0 {
		length = 12
	}

	raw := make([]byte, length)
	if _, err := rand.Read(raw); err != nil {
		for i := range raw {
			raw[i] = byte(i % len(alphaNum))
		}
	}

	token := make([]byte, length)
	for i, b := range raw {
		token[i] = alphaNum[int(b)%len(alphaNum)]
	}

	return string(token)
}
