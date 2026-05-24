package storage

import (
	"errors"
	"sync"
)

// Batch represents a batch of operations to be applied atomically
type Batch struct {
	ops []batchOp
	mu  sync.Mutex
}

type batchOp struct {
	opType uint32
	key    []byte
	value  []byte
}

// NewBatch creates a new batch
func NewBatch() *Batch {
	return &Batch{
		ops: make([]batchOp, 0),
	}
}

// Put adds a put operation to the batch
func (b *Batch) Put(key, value []byte) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.ops = append(b.ops, batchOp{
		opType: walOpPut,
		key:    key,
		value:  value,
	})
}

// Delete adds a delete operation to the batch
func (b *Batch) Delete(key []byte) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.ops = append(b.ops, batchOp{
		opType: walOpDelete,
		key:    key,
		value:  nil,
	})
}

// Len returns the number of operations in the batch
func (b *Batch) Len() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.ops)
}

// Write writes the batch to the database atomically
func (db *DB) Write(batch *Batch) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if db.closed {
		return errors.New("database is closed")
	}

	batch.mu.Lock()
	defer batch.mu.Unlock()

	// Write all operations to WAL
	for _, op := range batch.ops {
		if err := db.wal.Append(op.opType, op.key, op.value); err != nil {
			return err
		}
	}

	// Apply all operations to memTable
	for _, op := range batch.ops {
		switch op.opType {
		case walOpPut:
			db.memTable.Put(op.key, op.value, false)
		case walOpDelete:
			db.memTable.Put(op.key, nil, true)
		}
	}

	// Flush if memTable is full
	if db.memTable.Size() >= maxMemTableSize {
		if err := db.flushMemTable(); err != nil {
			return err
		}
	}

	return nil
}
