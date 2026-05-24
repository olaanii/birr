package storage

import (
	"encoding/binary"
	"fmt"
	"os"
)

// sstable represents a Sorted String Table on disk
type sstable struct {
	file   *os.File
	path   string
	index  *sstableIndex
	filter *bloomFilter
}

type sstableIndex struct {
	entries []indexEntry
}

type indexEntry struct {
	key       []byte
	offset    uint64
	blockSize uint32
}

type bloomFilter struct {
	bitset []byte
	hashes int
}

func createSSTable(path string, memTable *memTable) (*sstable, error) {
	file, err := os.Create(path)
	if err != nil {
		return nil, err
	}

	// Build index and filter
	index := &sstableIndex{}
	filter := newBloomFilter(memTable.Size() * 2)

	// Write data blocks
	it := memTable.Iterator()
	var offset uint64
	for it.Next() {
		key := it.Key()
		value := it.Value()

		if value.deleted {
			continue
		}

		// Add to bloom filter
		filter.add(key)

		// Write key-value pair
		keyLen := uint32(len(key))
		valLen := uint32(len(value.value))

		buf := make([]byte, 4+keyLen+4+valLen)
		binary.LittleEndian.PutUint32(buf[0:4], keyLen)
		copy(buf[4:4+keyLen], key)
		binary.LittleEndian.PutUint32(buf[4+keyLen:8+keyLen], valLen)
		copy(buf[8+keyLen:8+keyLen+valLen], value.value)

		if _, err := file.Write(buf); err != nil {
			file.Close()
			return nil, err
		}

		// Add to index
		index.entries = append(index.entries, indexEntry{
			key:       key,
			offset:    offset,
			blockSize: uint32(len(buf)),
		})

		offset += uint64(len(buf))
	}

	// Write index at the end
	indexOffset := offset
	for _, entry := range index.entries {
		keyLen := uint32(len(entry.key))
		buf := make([]byte, 4+keyLen+8+4)
		binary.LittleEndian.PutUint32(buf[0:4], keyLen)
		copy(buf[4:4+keyLen], entry.key)
		binary.LittleEndian.PutUint64(buf[4+keyLen:12+keyLen], entry.offset)
		binary.LittleEndian.PutUint32(buf[12+keyLen:16+keyLen], entry.blockSize)

		if _, err := file.Write(buf); err != nil {
			file.Close()
			return nil, err
		}
		offset += uint64(len(buf))
	}

	// Write footer: magic + index offset + index size
	footer := make([]byte, 4+8+8)
	copy(footer[0:4], []byte(sstableMagic))
	binary.LittleEndian.PutUint64(footer[4:12], indexOffset)
	binary.LittleEndian.PutUint64(footer[12:20], uint64(len(index.entries)))

	if _, err := file.Write(footer); err != nil {
		file.Close()
		return nil, err
	}

	if err := file.Sync(); err != nil {
		file.Close()
		return nil, err
	}

	return &sstable{
		file:   file,
		path:   path,
		index:  index,
		filter: filter,
	}, nil
}

func openSSTable(path string) (*sstable, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	// Read footer
	stat, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, err
	}

	footer := make([]byte, 20)
	if _, err := file.ReadAt(footer, stat.Size()-20); err != nil {
		file.Close()
		return nil, err
	}

	magic := string(footer[0:4])
	if magic != sstableMagic {
		file.Close()
		return nil, fmt.Errorf("invalid sstable magic: %s", magic)
	}

	indexOffset := binary.LittleEndian.Uint64(footer[4:12])
	indexSize := binary.LittleEndian.Uint64(footer[12:20])

	// Read index
	index := &sstableIndex{}
	filter := newBloomFilter(int(indexSize) * 2)

	for i := uint64(0); i < indexSize; i++ {
		// Read key length
		keyLenBuf := make([]byte, 4)
		if _, err := file.ReadAt(keyLenBuf, int64(indexOffset)); err != nil {
			file.Close()
			return nil, err
		}
		keyLen := binary.LittleEndian.Uint32(keyLenBuf)

		// Read key
		key := make([]byte, keyLen)
		if _, err := file.ReadAt(key, int64(indexOffset+4)); err != nil {
			file.Close()
			return nil, err
		}

		// Read offset and block size
		offsetBuf := make([]byte, 12)
		if _, err := file.ReadAt(offsetBuf, int64(indexOffset+4+uint64(keyLen))); err != nil {
			file.Close()
			return nil, err
		}
		offset := binary.LittleEndian.Uint64(offsetBuf[0:8])
		blockSize := binary.LittleEndian.Uint32(offsetBuf[8:12])

		index.entries = append(index.entries, indexEntry{
			key:       key,
			offset:    offset,
			blockSize: blockSize,
		})

		filter.add(key)

		indexOffset += 4 + uint64(keyLen) + 12
	}

	return &sstable{
		file:   file,
		path:   path,
		index:  index,
		filter: filter,
	}, nil
}

func (s *sstable) Get(key []byte) (*memEntry, bool, error) {
	// Check bloom filter first
	if !s.filter.mayContain(key) {
		return nil, false, nil
	}

	// Binary search in index
	low, high := 0, len(s.index.entries)-1
	for low <= high {
		mid := (low + high) / 2
		cmp := compareKeys(key, s.index.entries[mid].key)

		if cmp == 0 {
			// Found exact match in index, read from data
			return s.readEntry(s.index.entries[mid])
		} else if cmp < 0 {
			high = mid - 1
		} else {
			low = mid + 1
		}
	}

	// Not found in index
	return nil, false, nil
}

func (s *sstable) readEntry(entry indexEntry) (*memEntry, bool, error) {
	buf := make([]byte, entry.blockSize)
	if _, err := s.file.ReadAt(buf, int64(entry.offset)); err != nil {
		return nil, false, err
	}

	keyLen := binary.LittleEndian.Uint32(buf[0:4])
	key := buf[4 : 4+keyLen]
	valLen := binary.LittleEndian.Uint32(buf[4+keyLen : 8+keyLen])
	value := buf[8+keyLen : 8+keyLen+valLen]

	return &memEntry{
		key:     key,
		value:   value,
		deleted: false,
	}, true, nil
}

func (s *sstable) Close() error {
	return s.file.Close()
}

// bloomFilter is a simple bloom filter implementation
func newBloomFilter(size int) *bloomFilter {
	bitsetSize := (size + 7) / 8
	if bitsetSize < 64 {
		bitsetSize = 64
	}
	return &bloomFilter{
		bitset: make([]byte, bitsetSize),
		hashes: 3,
	}
}

func (bf *bloomFilter) add(key []byte) {
	for i := 0; i < bf.hashes; i++ {
		hash := bf.hash(key, i)
		idx := hash % uint(len(bf.bitset)*8)
		byteIdx := idx / 8
		bitIdx := idx % 8
		bf.bitset[byteIdx] |= 1 << bitIdx
	}
}

func (bf *bloomFilter) mayContain(key []byte) bool {
	for i := 0; i < bf.hashes; i++ {
		hash := bf.hash(key, i)
		idx := hash % uint(len(bf.bitset)*8)
		byteIdx := idx / 8
		bitIdx := idx % 8
		if bf.bitset[byteIdx]&(1<<bitIdx) == 0 {
			return false
		}
	}
	return true
}

func (bf *bloomFilter) hash(key []byte, seed int) uint {
	h := uint(seed)
	for _, b := range key {
		h = h*31 + uint(b)
	}
	return h
}
