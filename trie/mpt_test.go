package trie

import (
	"bytes"
	"ethiopia-chain/storage"
	"testing"
)

func TestBytesToNibbles(t *testing.T) {
	b := []byte{0xAB, 0xCD}
	nibbles := BytesToNibbles(b)

	expected := []byte{0xA, 0xB, 0xC, 0xD}
	if !bytes.Equal(nibbles, expected) {
		t.Fatalf("nibbles mismatch: got %v, want %v", nibbles, expected)
	}
}

func TestNibblesToBytes(t *testing.T) {
	nibbles := []byte{0xA, 0xB, 0xC, 0xD}
	b := NibblesToBytes(nibbles)

	expected := []byte{0xAB, 0xCD}
	if !bytes.Equal(b, expected) {
		t.Fatalf("bytes mismatch: got %v, want %v", b, expected)
	}
}

func TestCompactEncodeDecode(t *testing.T) {
	nibbles := []byte{0x1, 0x2, 0x3, 0x4, 0x5, 0x16} // with terminator
	compact := CompactEncode(nibbles)
	decoded := CompactDecode(compact)

	if !bytes.Equal(nibbles, decoded) {
		t.Fatalf("compact encode/decode mismatch: got %v, want %v", decoded, nibbles)
	}
}

func TestNewMPTrie(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	trie := NewMPTrie(db)
	if trie == nil {
		t.Fatal("trie is nil")
	}
	if trie.Root == nil {
		t.Fatal("root is nil")
	}
}

func TestMPTriePutAndGet(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	trie := NewMPTrie(db)

	key := []byte("test-key")
	value := []byte("test-value")

	if err := trie.Put(key, value); err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	retrieved, err := trie.Get(key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if !bytes.Equal(retrieved, value) {
		t.Fatalf("value mismatch: got %v, want %v", retrieved, value)
	}
}

func TestMPTrieMultipleKeys(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	trie := NewMPTrie(db)

	keys := [][]byte{
		[]byte("key1"),
		[]byte("key2"),
		[]byte("key3"),
		[]byte("key4"),
	}

	values := [][]byte{
		[]byte("value1"),
		[]byte("value2"),
		[]byte("value3"),
		[]byte("value4"),
	}

	for i, key := range keys {
		if err := trie.Put(key, values[i]); err != nil {
			t.Fatalf("Put failed for key %s: %v", key, err)
		}
	}

	for i, key := range keys {
		retrieved, err := trie.Get(key)
		if err != nil {
			t.Fatalf("Get failed for key %s: %v", key, err)
		}
		if !bytes.Equal(retrieved, values[i]) {
			t.Fatalf("value mismatch for key %s", key)
		}
	}
}

func TestMPTrieDelete(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	trie := NewMPTrie(db)

	key := []byte("test-key")
	value := []byte("test-value")

	if err := trie.Put(key, value); err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	if err := trie.Delete(key); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	_, err = trie.Get(key)
	if err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestMPTrieGetRoot(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	trie := NewMPTrie(db)

	root1 := trie.GetRoot()
	if len(root1) != 32 {
		t.Fatalf("root hash length: got %d, want 32", len(root1))
	}

	key := []byte("test-key")
	value := []byte("test-value")

	if err := trie.Put(key, value); err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	root2 := trie.GetRoot()
	if bytes.Equal(root1, root2) {
		t.Fatal("root hash should change after Put")
	}
}

func TestMPTrieCommit(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	trie := NewMPTrie(db)

	key := []byte("test-key")
	value := []byte("test-value")

	if err := trie.Put(key, value); err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	if err := trie.Commit(); err != nil {
		t.Fatalf("Commit failed: %v", err)
	}

	// Verify root is stored in DB
	root := trie.GetRoot()
	_, err = db.Get(root)
	if err != nil {
		t.Fatalf("root not found in DB: %v", err)
	}
}

func TestCommonPrefixLength(t *testing.T) {
	tests := []struct {
		a, b     []byte
		expected int
	}{
		{[]byte{1, 2, 3}, []byte{1, 2, 4}, 2},
		{[]byte{1, 2, 3}, []byte{4, 5, 6}, 0},
		{[]byte{1, 2, 3}, []byte{1, 2, 3}, 3},
		{[]byte{1, 2}, []byte{1, 2, 3, 4}, 2},
	}

	for _, tt := range tests {
		result := CommonPrefixLength(tt.a, tt.b)
		if result != tt.expected {
			t.Fatalf("CommonPrefixLength(%v, %v) = %d, want %d", tt.a, tt.b, result, tt.expected)
		}
	}
}
