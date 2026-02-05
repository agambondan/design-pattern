package usecase

import (
	"crypto/rand"
	"encoding/hex"
)

func newTraceID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "trace-id-fallback"
	}
	return hex.EncodeToString(b[:])
}
