package crypto

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
)

var (
	ErrInvalidSignature = errors.New("invalid signature")
	ErrInvalidPublicKey = errors.New("invalid public key")
)

// GenerateKeyPair generates a new ECDSA key pair using P-256 curve
func GenerateKeyPair() (*ecdsa.PrivateKey, error) {
	return ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
}

// Sign signs a hash with the private key using ECDSA
// Returns a 64-byte signature (r || s)
func Sign(privKey *ecdsa.PrivateKey, hash []byte) ([]byte, error) {
	if privKey == nil {
		return nil, errors.New("private key is nil")
	}
	if len(hash) != 32 {
		return nil, errors.New("hash must be 32 bytes")
	}

	r, s, err := ecdsa.Sign(rand.Reader, privKey, hash)
	if err != nil {
		return nil, fmt.Errorf("failed to sign: %w", err)
	}

	// Encode r and s as 32-byte big-endian values
	sig := make([]byte, 64)
	rBytes := r.Bytes()
	sBytes := s.Bytes()

	copy(sig[32-len(rBytes):], rBytes)
	copy(sig[64-len(sBytes):], sBytes)

	return sig, nil
}

// Verify verifies a signature against a hash and public key
func Verify(pubKey *ecdsa.PublicKey, hash, sig []byte) bool {
	if pubKey == nil {
		return false
	}
	if len(hash) != 32 {
		return false
	}
	if len(sig) != 64 {
		return false
	}

	// Decode r and s from signature
	r := new(big.Int).SetBytes(sig[:32])
	s := new(big.Int).SetBytes(sig[32:])

	return ecdsa.Verify(pubKey, hash, r, s)
}

// RecoverPubKey recovers the public key from a signature and hash
// This is a simplified recovery - in production, you'd use the full ECDSA recovery algorithm
func RecoverPubKey(hash, sig []byte) (*ecdsa.PublicKey, error) {
	// Note: Full ECDSA public key recovery is complex and requires
	// additional metadata (recovery ID). For this implementation,
	// we'll use a simplified approach where the caller must know
	// the public key or we implement full recovery later.
	// For now, this is a placeholder that demonstrates the interface.
	return nil, errors.New("full ECDSA recovery not implemented - use Verify with known public key")
}

// PubKeyToAddress converts a public key to a 20-byte address
// Address is the last 20 bytes of the SHA-256 hash of the public key bytes
func PubKeyToAddress(pubKey *ecdsa.PublicKey) [20]byte {
	if pubKey == nil {
		return [20]byte{}
	}

	pubKeyBytes := elliptic.Marshal(pubKey.Curve, pubKey.X, pubKey.Y)
	hash := sha256.Sum256(pubKeyBytes)

	var addr [20]byte
	copy(addr[:], hash[12:]) // Take last 20 bytes
	return addr
}

// PubKeyToHex converts a public key to a hex string
func PubKeyToHex(pubKey *ecdsa.PublicKey) string {
	if pubKey == nil {
		return ""
	}
	pubKeyBytes := elliptic.Marshal(pubKey.Curve, pubKey.X, pubKey.Y)
	return hex.EncodeToString(pubKeyBytes)
}

// HexToPubKey converts a hex string to a public key
func HexToPubKey(hexStr string) (*ecdsa.PublicKey, error) {
	pubKeyBytes, err := hex.DecodeString(hexStr)
	if err != nil {
		return nil, fmt.Errorf("failed to decode hex: %w", err)
	}

	x, y := elliptic.Unmarshal(elliptic.P256(), pubKeyBytes)
	if x == nil {
		return nil, ErrInvalidPublicKey
	}

	return &ecdsa.PublicKey{
		Curve: elliptic.P256(),
		X:     x,
		Y:     y,
	}, nil
}

// AddressToHex converts a 20-byte address to a hex string
func AddressToHex(addr [20]byte) string {
	return hex.EncodeToString(addr[:])
}

// HexToAddress converts a hex string to a 20-byte address
func HexToAddress(hexStr string) ([20]byte, error) {
	var addr [20]byte
	bytes, err := hex.DecodeString(hexStr)
	if err != nil {
		return addr, fmt.Errorf("failed to decode hex: %w", err)
	}
	if len(bytes) != 20 {
		return addr, errors.New("address must be 20 bytes")
	}
	copy(addr[:], bytes)
	return addr, nil
}

// PrivKeyToHex converts a private key to a hex string (D parameter only)
func PrivKeyToHex(privKey *ecdsa.PrivateKey) string {
	if privKey == nil {
		return ""
	}
	return hex.EncodeToString(privKey.D.Bytes())
}

// HexToPrivKey converts a hex string to a private key
func HexToPrivKey(hexStr string) (*ecdsa.PrivateKey, error) {
	d, err := hex.DecodeString(hexStr)
	if err != nil {
		return nil, fmt.Errorf("failed to decode hex: %w", err)
	}

	privKey := new(ecdsa.PrivateKey)
	privKey.PublicKey.Curve = elliptic.P256()
	privKey.D = new(big.Int).SetBytes(d)
	privKey.PublicKey.X, privKey.PublicKey.Y = privKey.PublicKey.Curve.ScalarBaseMult(d)

	return privKey, nil
}
