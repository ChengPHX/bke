package containerd

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

const IDLength = 64

// GenerateID generates a random ID of length IDLength.
func GenerateID() string {
	bytesLength := IDLength / 2
	b := make([]byte, bytesLength)
	m, err := rand.Read(b)
	if err != nil {
		panic(err)
	}
	if m != bytesLength {
		panic(fmt.Errorf("expected %d bytes, got %d bytes", bytesLength, m))
	}
	return hex.EncodeToString(b)
}
