package trie

import (
	"bytes"
)

// Nibble encoding for Merkle Patricia Trie
// Each byte is split into two nibbles (4 bits each)

// BytesToNibbles converts a byte slice to nibbles
func BytesToNibbles(b []byte) []byte {
	nibbles := make([]byte, len(b)*2)
	for i, byte := range b {
		nibbles[i*2] = byte >> 4
		nibbles[i*2+1] = byte & 0x0F
	}
	return nibbles
}

// NibblesToBytes converts nibbles back to bytes
func NibblesToBytes(nibbles []byte) []byte {
	if len(nibbles)%2 != 0 {
		// Pad with zero if odd length
		nibbles = append([]byte{0}, nibbles...)
	}
	bytes := make([]byte, len(nibbles)/2)
	for i := 0; i < len(bytes); i++ {
		bytes[i] = nibbles[i*2]<<4 | nibbles[i*2+1]
	}
	return bytes
}

// CompactEncode encodes nibbles using compact encoding
// Used for keys in the trie
func CompactEncode(nibbles []byte) []byte {
	// Add terminator if it's a leaf node
	terminator := byte(0)
	if len(nibbles) > 0 && nibbles[len(nibbles)-1] == 16 {
		terminator = 2
		nibbles = nibbles[:len(nibbles)-1]
	} else if len(nibbles) > 0 {
		terminator = 1
	}

	// Determine if odd length
	oddlen := byte(0)
	if len(nibbles)%2 == 1 {
		oddlen = 1
	}

	// Create compact encoding
	var buf bytes.Buffer
	buf.WriteByte(16*terminator + 16*oddlen + byte(len(nibbles)/2))

	if oddlen == 1 {
		buf.WriteByte(nibbles[0])
	}

	for i := int(oddlen); i < len(nibbles); i += 2 {
		buf.WriteByte(nibbles[i]<<4 | nibbles[i+1])
	}

	return buf.Bytes()
}

// CompactDecode decodes compact encoded nibbles
func CompactDecode(compact []byte) []byte {
	if len(compact) == 0 {
		return []byte{}
	}

	terminator := (compact[0] >> 4) & 0x03
	oddlen := (compact[0] >> 4) & 0x01

	var nibbles []byte

	if oddlen == 1 {
		nibbles = append(nibbles, compact[1]&0x0F)
		for i := 2; i < len(compact); i++ {
			nibbles = append(nibbles, compact[i]>>4, compact[i]&0x0F)
		}
	} else {
		for i := 1; i < len(compact); i++ {
			nibbles = append(nibbles, compact[i]>>4, compact[i]&0x0F)
		}
	}

	if terminator == 2 {
		nibbles = append(nibbles, 16)
	}

	return nibbles
}

// CommonPrefixLength returns the length of the common prefix of two nibble slices
func CommonPrefixLength(a, b []byte) int {
	minLen := len(a)
	if len(b) < minLen {
		minLen = len(b)
	}

	for i := 0; i < minLen; i++ {
		if a[i] != b[i] {
			return i
		}
	}

	return minLen
}
