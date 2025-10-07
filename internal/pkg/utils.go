package pkg

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

// GenerateID creates a time-prefixed random ID like: prefix + YYYYMMDDhhmmss + _ + 8hex
func GenerateID(prefix string) string {
now := time.Now().Format("20060102150405")
b := make([]byte, 4)
_, _ = rand.Read(b)
return prefix + now + "_" + hex.EncodeToString(b)
}