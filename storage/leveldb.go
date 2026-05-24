package storage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

var (
	ErrNotFound      = errors.New("key not found")
	ErrCorruptedData = errors.New("corrupted data")
)

// LevelDB-compatible storage implementation
// Uses SSTable (Sorted String Table) format with MemTable and WAL

const (
	maxMemTableSize = 4 * 1024 * 1024 // 4MB
	sstableMagic    = "LDBS"
)

// DB represents a LevelDB-compatible database
type DB struct {
	dir       string
	memTable  *memTable
	immutable *memTable
	sstables  []*sstable
	wal       *wal
	mu        sync.RWMutex
	closed    bool
}

// Open opens or creates a database at the given directory
func Open(dir string) (*DB, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory: %w", err)
	}

	db := &DB{
		dir:      dir,
		memTable: newMemTable(),
	}

	// Load existing SSTables
	if err := db.loadSSTables(); err != nil {
		return nil, fmt.Errorf("failed to load SSTables: %w", err)
	}

	// Open WAL
	walPath := filepath.Join(dir, "wal.log")
	wal, err := openWAL(walPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open WAL: %w", err)
	}
	db.wal = wal

	// Replay WAL to restore memtable
	if err := db.replayWAL(); err != nil {
		return nil, fmt.Errorf("failed to replay WAL: %w", err)
	}

	return db, nil
}

// Get retrieves a value by key
func (db *DB) Get(key []byte) ([]byte, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	if db.closed {
		return nil, errors.New("database is closed")
	}

	// Check memTable first
	if val, ok := db.memTable.Get(key); ok {
		if val.deleted {
			return nil, ErrNotFound
		}
		return val.value, nil
	}

	// Check immutable memTable
	if db.immutable != nil {
		if val, ok := db.immutable.Get(key); ok {
			if val.deleted {
				return nil, ErrNotFound
			}
			return val.value, nil
		}
	}

	// Check SSTables in reverse order (newest first)
	for i := len(db.sstables) - 1; i >= 0; i-- {
		val, ok, err := db.sstables[i].Get(key)
		if err != nil {
			return nil, err
		}
		if ok {
			if val.deleted {
				return nil, ErrNotFound
			}
			return val.value, nil
		}
	}

	return nil, ErrNotFound
}

// Put stores a key-value pair
func (db *DB) Put(key, value []byte) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if db.closed {
		return errors.New("database is closed")
	}

	// Write to WAL
	if err := db.wal.Append(walOpPut, key, value); err != nil {
		return fmt.Errorf("failed to write to WAL: %w", err)
	}

	// Write to memTable
	db.memTable.Put(key, value, false)

	// Flush if memTable is full
	if db.memTable.Size() >= maxMemTableSize {
		if err := db.flushMemTable(); err != nil {
			return fmt.Errorf("failed to flush memTable: %w", err)
		}
	}

	return nil
}

// Delete removes a key-value pair
func (db *DB) Delete(key []byte) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if db.closed {
		return errors.New("database is closed")
	}

	// Write to WAL
	if err := db.wal.Append(walOpDelete, key, nil); err != nil {
		return fmt.Errorf("failed to write to WAL: %w", err)
	}

	// Write to memTable as deletion
	db.memTable.Put(key, nil, true)

	return nil
}

// Close closes the database
func (db *DB) Close() error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if db.closed {
		return nil
	}

	// Flush remaining memTable
	if db.memTable.Size() > 0 {
		if err := db.flushMemTable(); err != nil {
			return fmt.Errorf("failed to flush memTable on close: %w", err)
		}
	}

	// Close WAL
	if err := db.wal.Close(); err != nil {
		return fmt.Errorf("failed to close WAL: %w", err)
	}

	db.closed = true
	return nil
}

// flushMemTable flushes the current memTable to disk as an SSTable
func (db *DB) flushMemTable() error {
	// Make current memTable immutable
	db.immutable = db.memTable
	db.memTable = newMemTable()

	// Create new SSTable from immutable memTable
	sstablePath := filepath.Join(db.dir, fmt.Sprintf("sstable_%d.db", len(db.sstables)))
	sstable, err := createSSTable(sstablePath, db.immutable)
	if err != nil {
		return fmt.Errorf("failed to create SSTable: %w", err)
	}

	db.sstables = append(db.sstables, sstable)
	db.immutable = nil

	// Clear WAL after successful flush
	if err := db.wal.Truncate(); err != nil {
		return fmt.Errorf("failed to truncate WAL: %w", err)
	}

	return nil
}

// loadSSTables loads existing SSTables from disk
func (db *DB) loadSSTables() error {
	entries, err := os.ReadDir(db.dir)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if !entry.IsDir() && len(entry.Name()) > 8 && entry.Name()[:8] == "sstable_" {
			sstablePath := filepath.Join(db.dir, entry.Name())
			sstable, err := openSSTable(sstablePath)
			if err != nil {
				return fmt.Errorf("failed to open SSTable %s: %w", entry.Name(), err)
			}
			db.sstables = append(db.sstables, sstable)
		}
	}

	return nil
}

// replayWAL replays the WAL to restore the memTable
func (db *DB) replayWAL() error {
	ops, err := db.wal.ReadAll()
	if err != nil {
		return err
	}

	for _, op := range ops {
		switch op.opType {
		case walOpPut:
			db.memTable.Put(op.key, op.value, false)
		case walOpDelete:
			db.memTable.Put(op.key, nil, true)
		}
	}

	return nil
}

// memTable is an in-memory sorted key-value store
type memTable struct {
	mu   sync.RWMutex
	tree *skipList
	size int
}

type memEntry struct {
	key     []byte
	value   []byte
	deleted bool
}

func newMemTable() *memTable {
	return &memTable{
		tree: newSkipList(),
	}
}

func (m *memTable) Get(key []byte) (*memEntry, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.tree.Get(key)
}

func (m *memTable) Put(key, value []byte, deleted bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	entry := &memEntry{
		key:     key,
		value:   value,
		deleted: deleted,
	}

	m.tree.Put(key, entry)
	m.size += len(key)
	if !deleted {
		m.size += len(value)
	}
}

func (m *memTable) Size() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.size
}

func (m *memTable) Iterator() *memTableIterator {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return &memTableIterator{
		iter: m.tree.Iterator(),
	}
}

type memTableIterator struct {
	iter *skipListIterator
}

func (it *memTableIterator) Next() bool {
	return it.iter.Next()
}

func (it *memTableIterator) Key() []byte {
	return it.iter.Key()
}

func (it *memTableIterator) Value() *memEntry {
	return it.iter.Value()
}

// skipList is a simple skip list implementation for ordered key-value storage
type skipList struct {
	head *skipListNode
	mu   sync.RWMutex
}

type skipListNode struct {
	key     []byte
	value   *memEntry
	forward []*skipListNode
	level   int
}

const (
	maxSkipListLevel = 16
	skipListP        = 0.5
)

func newSkipList() *skipList {
	return &skipList{
		head: &skipListNode{
			forward: make([]*skipListNode, maxSkipListLevel),
		},
	}
}

func (sl *skipList) Get(key []byte) (*memEntry, bool) {
	sl.mu.RLock()
	defer sl.mu.RUnlock()

	x := sl.head
	for i := maxSkipListLevel - 1; i >= 0; i-- {
		for x.forward[i] != nil && compareKeys(x.forward[i].key, key) < 0 {
			x = x.forward[i]
		}
	}

	x = x.forward[0]
	if x != nil && compareKeys(x.key, key) == 0 {
		return x.value, true
	}

	return nil, false
}

func (sl *skipList) Put(key []byte, value *memEntry) {
	sl.mu.Lock()
	defer sl.mu.Unlock()

	update := make([]*skipListNode, maxSkipListLevel)
	x := sl.head

	for i := maxSkipListLevel - 1; i >= 0; i-- {
		for x.forward[i] != nil && compareKeys(x.forward[i].key, key) < 0 {
			x = x.forward[i]
		}
		update[i] = x
	}

	x = x.forward[0]
	if x != nil && compareKeys(x.key, key) == 0 {
		// Update existing key
		x.value = value
		return
	}

	// Insert new node
	level := sl.randomLevel()
	newNode := &skipListNode{
		key:     key,
		value:   value,
		forward: make([]*skipListNode, level),
		level:   level,
	}

	for i := 0; i < level; i++ {
		newNode.forward[i] = update[i].forward[i]
		update[i].forward[i] = newNode
	}
}

func (sl *skipList) randomLevel() int {
	level := 1
	for level < maxSkipListLevel && float64(int(sl.random())%100)/100.0 < skipListP {
		level++
	}
	return level
}

func (sl *skipList) random() int {
	// Simple pseudo-random number generator
	sl.head.level = (sl.head.level*1103515245 + 12345) & 0x7fffffff
	return sl.head.level
}

func (sl *skipList) Iterator() *skipListIterator {
	return &skipListIterator{
		sl:  sl,
		cur: sl.head.forward[0],
	}
}

type skipListIterator struct {
	sl  *skipList
	cur *skipListNode
}

func (it *skipListIterator) Next() bool {
	if it.cur == nil {
		return false
	}
	it.cur = it.cur.forward[0]
	return it.cur != nil
}

func (it *skipListIterator) Key() []byte {
	if it.cur == nil {
		return nil
	}
	return it.cur.key
}

func (it *skipListIterator) Value() *memEntry {
	if it.cur == nil {
		return nil
	}
	return it.cur.value
}

func compareKeys(a, b []byte) int {
	minLen := len(a)
	if len(b) < minLen {
		minLen = len(b)
	}
	for i := 0; i < minLen; i++ {
		if a[i] < b[i] {
			return -1
		}
		if a[i] > b[i] {
			return 1
		}
	}
	if len(a) < len(b) {
		return -1
	}
	if len(a) > len(b) {
		return 1
	}
	return 0
}
