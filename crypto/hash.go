package crypto

import (
	"crypto/sha256"
	"encoding/hex"
)

// Hash computes SHA-256 hash of data
func Hash(data []byte) []byte {
	h := sha256.Sum256(data)
	return h[:]
}

// HashToHex computes SHA-256 hash and returns hex string
func HashToHex(data []byte) string {
	return hex.EncodeToString(Hash(data))
}

// HashString computes SHA-256 hash of a string
func HashString(s string) []byte {
	return Hash([]byte(s))
}

// HashHexToBytes converts a hex hash string to bytes
func HashHexToBytes(hexStr string) ([]byte, error) {
	return hex.DecodeString(hexStr)
}

// DoubleHash computes SHA-256 of SHA-256 (bitcoin-style)
func DoubleHash(data []byte) []byte {
	first := sha256.Sum256(data)
	second := sha256.Sum256(first[:])
	return second[:]
}

// HashEqual checks if two hash slices are equal
func HashEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
