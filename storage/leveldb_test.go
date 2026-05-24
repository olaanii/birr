package storage

import (
	"testing"
)

func TestDBOpen(t *testing.T) {
	dir := t.TempDir()
	db, err := Open(dir)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer db.Close()

	if db == nil {
		t.Fatal("db is nil")
	}
}

func TestDBPutAndGet(t *testing.T) {
	dir := t.TempDir()
	db, err := Open(dir)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer db.Close()

	key := []byte("test-key")
	value := []byte("test-value")

	if err := db.Put(key, value); err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	retrieved, err := db.Get(key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if string(retrieved) != string(value) {
		t.Fatalf("value mismatch: got %s, want %s", retrieved, value)
	}
}

func TestDBDelete(t *testing.T) {
	dir := t.TempDir()
	db, err := Open(dir)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer db.Close()

	key := []byte("test-key")
	value := []byte("test-value")

	if err := db.Put(key, value); err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	if err := db.Delete(key); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	_, err = db.Get(key)
	if err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestDBPersistence(t *testing.T) {
	dir := t.TempDir()

	// Write to first DB
	db1, err := Open(dir)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}

	key := []byte("persistent-key")
	value := []byte("persistent-value")

	if err := db1.Put(key, value); err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	if err := db1.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	// Reopen and read
	db2, err := Open(dir)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer db2.Close()

	retrieved, err := db2.Get(key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if string(retrieved) != string(value) {
		t.Fatalf("value mismatch: got %s, want %s", retrieved, value)
	}
}

func TestDBBatch(t *testing.T) {
	dir := t.TempDir()
	db, err := Open(dir)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer db.Close()

	batch := NewBatch()
	batch.Put([]byte("key1"), []byte("value1"))
	batch.Put([]byte("key2"), []byte("value2"))
	batch.Put([]byte("key3"), []byte("value3"))

	if err := db.Write(batch); err != nil {
		t.Fatalf("Write failed: %v", err)
	}

	// Verify all values
	for i := 1; i <= 3; i++ {
		key := []byte(string(rune('0'+i)) + "key")
		value := []byte(string(rune('0'+i)) + "value")
		retrieved, err := db.Get(key)
		if err != nil {
			t.Fatalf("Get failed for key %s: %v", key, err)
		}
		if string(retrieved) != string(value) {
			t.Fatalf("value mismatch for key %s", key)
		}
	}
}

func TestMemTable(t *testing.T) {
	mt := newMemTable()

	key1 := []byte("key1")
	value1 := []byte("value1")
	mt.Put(key1, value1, false)

	entry, ok := mt.Get(key1)
	if !ok {
		t.Fatal("key not found")
	}
	if string(entry.value) != string(value1) {
		t.Fatalf("value mismatch: got %s, want %s", entry.value, value1)
	}

	// Test deletion
	mt.Put(key1, nil, true)
	entry, ok = mt.Get(key1)
	if !ok {
		t.Fatal("key not found after deletion")
	}
	if !entry.deleted {
		t.Fatal("entry should be marked as deleted")
	}
}

func TestSkipList(t *testing.T) {
	sl := newSkipList()

	key1 := []byte("key1")
	key2 := []byte("key2")
	key3 := []byte("key3")

	entry1 := &memEntry{key: key1, value: []byte("value1")}
	entry2 := &memEntry{key: key2, value: []byte("value2")}
	entry3 := &memEntry{key: key3, value: []byte("value3")}

	sl.Put(key1, entry1)
	sl.Put(key2, entry2)
	sl.Put(key3, entry3)

	// Test retrieval
	retrieved, ok := sl.Get(key2)
	if !ok {
		t.Fatal("key2 not found")
	}
	if retrieved != entry2 {
		t.Fatal("retrieved entry mismatch")
	}

	// Test iteration
	it := sl.Iterator()
	count := 0
	for it.Next() {
		count++
	}
	if count != 3 {
		t.Fatalf("iteration count: got %d, want 3", count)
	}
}

func TestBloomFilter(t *testing.T) {
	bf := newBloomFilter(100)

	key1 := []byte("key1")
	key2 := []byte("key2")

	bf.add(key1)
	bf.add(key2)

	if !bf.mayContain(key1) {
		t.Fatal("bloom filter should contain key1")
	}
	if !bf.mayContain(key2) {
		t.Fatal("bloom filter should contain key2")
	}

	// Bloom filter may have false positives, but should not have false negatives
	key3 := []byte("key3")
	// This might be a false positive, which is acceptable for bloom filters
	_ = bf.mayContain(key3)
}
