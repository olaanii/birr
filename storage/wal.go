package storage

import (
	"encoding/binary"
	"errors"
	"os"
	"sync"
)

const (
	walOpPut    = 1
	walOpDelete = 2
	walHeader   = 8 // checksum (4) + length (4)
)

type walOp struct {
	opType uint32
	key    []byte
	value  []byte
}

// wal is a Write-Ahead Log for crash recovery
type wal struct {
	file   *os.File
	path   string
	mu     sync.Mutex
	offset int64
}

func openWAL(path string) (*wal, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}

	stat, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, err
	}

	return &wal{
		file:   file,
		path:   path,
		offset: stat.Size(),
	}, nil
}

func (w *wal) Append(opType uint32, key, value []byte) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	// Calculate total length
	keyLen := uint32(len(key))
	valLen := uint32(len(value))
	totalLen := 4 + 4 + keyLen + valLen // opType + keyLen + key + valLen + value

	// Write header: checksum (4) + length (4)
	buf := make([]byte, walHeader+totalLen)
	binary.LittleEndian.PutUint32(buf[0:4], computeChecksum(opType, keyLen, valLen, key, value))
	binary.LittleEndian.PutUint32(buf[4:8], totalLen)

	// Write opType
	binary.LittleEndian.PutUint32(buf[8:12], opType)

	// Write key length and key
	binary.LittleEndian.PutUint32(buf[12:16], keyLen)
	copy(buf[16:16+keyLen], key)

	// Write value length and value
	binary.LittleEndian.PutUint32(buf[16+keyLen:20+keyLen], valLen)
	copy(buf[20+keyLen:20+keyLen+valLen], value)

	if _, err := w.file.Write(buf); err != nil {
		return err
	}

	if err := w.file.Sync(); err != nil {
		return err
	}

	w.offset += int64(len(buf))
	return nil
}

func (w *wal) ReadAll() ([]walOp, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if _, err := w.file.Seek(0, 0); err != nil {
		return nil, err
	}

	var ops []walOp
	buf := make([]byte, 4096)
	offset := int64(0)

	for {
		// Read header
		header := make([]byte, walHeader)
		if _, err := w.file.ReadAt(header, offset); err != nil {
			if errors.Is(err, os.ErrClosed) || errors.Is(err, os.ErrNotExist) {
				break
			}
			if err.Error() == "EOF" {
				break
			}
			return nil, err
		}

		storedChecksum := binary.LittleEndian.Uint32(header[0:4])
		length := binary.LittleEndian.Uint32(header[4:8])

		// Read data
		if int(length) > len(buf) {
			buf = make([]byte, length)
		}

		if _, err := w.file.ReadAt(buf[:length], offset+walHeader); err != nil {
			if err.Error() == "EOF" {
				break
			}
			return nil, err
		}

		// Verify checksum
		opType := binary.LittleEndian.Uint32(buf[0:4])
		keyLen := binary.LittleEndian.Uint32(buf[4:8])
		valLen := binary.LittleEndian.Uint32(buf[8+keyLen : 12+keyLen])
		key := buf[8 : 8+keyLen]
		value := buf[12+keyLen : 12+keyLen+valLen]

		expectedChecksum := computeChecksum(opType, keyLen, valLen, key, value)
		if storedChecksum != expectedChecksum {
			return nil, errors.New("WAL checksum mismatch")
		}

		ops = append(ops, walOp{
			opType: opType,
			key:    key,
			value:  value,
		})

		offset += walHeader + int64(length)
	}

	return ops, nil
}

func (w *wal) Truncate() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if err := w.file.Truncate(0); err != nil {
		return err
	}

	if _, err := w.file.Seek(0, 0); err != nil {
		return err
	}

	w.offset = 0
	return nil
}

func (w *wal) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.file.Close()
}

func computeChecksum(opType, keyLen, valLen uint32, key, value []byte) uint32 {
	// Simple checksum implementation
	c := opType ^ keyLen ^ valLen
	for _, b := range key {
		c ^= uint32(b)
	}
	for _, b := range value {
		c ^= uint32(b)
	}
	return c
}
