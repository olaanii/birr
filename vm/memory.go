package vm

import (
	"errors"
)

var (
	ErrMemoryOutOfBounds = errors.New("memory out of bounds")
)

const (
	maxMemorySize = 1024 * 1024 // 1MB
)

// Memory represents the VM memory
type Memory struct {
	data []byte
}

// NewMemory creates a new memory instance
func NewMemory() *Memory {
	return &Memory{
		data: make([]byte, 0),
	}
}

// Set sets a value at the given offset
func (m *Memory) Set(offset uint64, value []byte) error {
	end := offset + uint64(len(value))
	if end > maxMemorySize {
		return ErrMemoryOutOfBounds
	}

	// Expand memory if necessary
	if end > uint64(len(m.data)) {
		newData := make([]byte, end)
		copy(newData, m.data)
		m.data = newData
	}

	copy(m.data[offset:end], value)
	return nil
}

// Get gets a value at the given offset
func (m *Memory) Get(offset uint64, size uint64) ([]byte, error) {
	end := offset + size
	if end > uint64(len(m.data)) {
		return nil, ErrMemoryOutOfBounds
	}

	result := make([]byte, size)
	copy(result, m.data[offset:end])
	return result, nil
}

// Len returns the current memory size
func (m *Memory) Len() uint64 {
	return uint64(len(m.data))
}

// Grow grows memory to the specified size
func (m *Memory) Grow(size uint64) error {
	if size > maxMemorySize {
		return ErrMemoryOutOfBounds
	}

	if size > uint64(len(m.data)) {
		newData := make([]byte, size)
		copy(newData, m.data)
		m.data = newData
	}

	return nil
}

// Clear clears the memory
func (m *Memory) Clear() {
	m.data = m.data[:0]
}
