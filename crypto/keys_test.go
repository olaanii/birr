package crypto

import (
	"testing"
)

func TestGenerateKeyPair(t *testing.T) {
	privKey, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}
	if privKey == nil {
		t.Fatal("private key is nil")
	}
	if privKey.PublicKey.X == nil || privKey.PublicKey.Y == nil {
		t.Fatal("public key components are nil")
	}
}

func TestSignAndVerify(t *testing.T) {
	privKey, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}

	hash := Hash([]byte("test message"))
	sig, err := Sign(privKey, hash)
	if err != nil {
		t.Fatalf("Sign failed: %v", err)
	}
	if len(sig) != 64 {
		t.Fatalf("signature length is %d, expected 64", len(sig))
	}

	if !Verify(&privKey.PublicKey, hash, sig) {
		t.Fatal("signature verification failed")
	}

	// Test with wrong hash
	wrongHash := Hash([]byte("wrong message"))
	if Verify(&privKey.PublicKey, wrongHash, sig) {
		t.Fatal("signature verified with wrong hash")
	}
}

func TestPubKeyToAddress(t *testing.T) {
	privKey, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}

	addr := PubKeyToAddress(&privKey.PublicKey)
	if len(addr) != 20 {
		t.Fatalf("address length is %d, expected 20", len(addr))
	}

	// Test that same key produces same address
	addr2 := PubKeyToAddress(&privKey.PublicKey)
	if addr != addr2 {
		t.Fatal("same key produced different addresses")
	}
}

func TestAddressHexConversion(t *testing.T) {
	privKey, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}

	addr := PubKeyToAddress(&privKey.PublicKey)
	hexAddr := AddressToHex(addr)

	addr2, err := HexToAddress(hexAddr)
	if err != nil {
		t.Fatalf("HexToAddress failed: %v", err)
	}

	if addr != addr2 {
		t.Fatal("address conversion failed")
	}
}

func TestPrivKeyHexConversion(t *testing.T) {
	privKey, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}

	hexKey := PrivKeyToHex(privKey)
	if hexKey == "" {
		t.Fatal("PrivKeyToHex returned empty string")
	}

	privKey2, err := HexToPrivKey(hexKey)
	if err != nil {
		t.Fatalf("HexToPrivKey failed: %v", err)
	}

	if privKey.D.Cmp(privKey2.D) != 0 {
		t.Fatal("private key D values don't match")
	}
}

func TestPubKeyHexConversion(t *testing.T) {
	privKey, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}

	hexKey := PubKeyToHex(&privKey.PublicKey)
	if hexKey == "" {
		t.Fatal("PubKeyToHex returned empty string")
	}

	pubKey2, err := HexToPubKey(hexKey)
	if err != nil {
		t.Fatalf("HexToPubKey failed: %v", err)
	}

	if privKey.PublicKey.X.Cmp(pubKey2.X) != 0 || privKey.PublicKey.Y.Cmp(pubKey2.Y) != 0 {
		t.Fatal("public key components don't match")
	}
}

func TestHash(t *testing.T) {
	data := []byte("test data")
	hash1 := Hash(data)
	hash2 := Hash(data)

	if !HashEqual(hash1, hash2) {
		t.Fatal("same data produced different hashes")
	}

	hash3 := Hash([]byte("different data"))
	if HashEqual(hash1, hash3) {
		t.Fatal("different data produced same hash")
	}
}

func TestHashToHex(t *testing.T) {
	data := []byte("test data")
	hash := Hash(data)
	hexHash := HashToHex(data)

	hashFromHex, err := HashHexToBytes(hexHash)
	if err != nil {
		t.Fatalf("HashHexToBytes failed: %v", err)
	}

	if !HashEqual(hash, hashFromHex) {
		t.Fatal("hash conversion failed")
	}
}
