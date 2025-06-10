package containerd

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

const IDLen = 64

// GenerateID generates a random ID of length IDLength.
func GenerateID() string {
	bytesLength := IDLen / 2
	b := make([]byte, bytesLength)
	len, err := rand.Read(b)
	if err != nil {
		panic(err)
	}
	if len != bytesLength {
		panic(fmt.Errorf("expected %d bytes, got %d bytes", bytesLength, len))
	}
	return hex.EncodeToString(b)
}
