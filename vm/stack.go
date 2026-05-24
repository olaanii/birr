package vm

import (
	"errors"
	"fmt"
)

var (
	ErrStackUnderflow = errors.New("stack underflow")
	ErrStackOverflow  = errors.New("stack overflow")
)

const (
	maxStackSize = 1024
)

// Stack represents the VM stack
type Stack struct {
	data [][]byte
}

// NewStack creates a new stack
func NewStack() *Stack {
	return &Stack{
		data: make([][]byte, 0, maxStackSize),
	}
}

// Push pushes a value onto the stack
func (s *Stack) Push(value []byte) error {
	if len(s.data) >= maxStackSize {
		return ErrStackOverflow
	}
	s.data = append(s.data, value)
	return nil
}

// Pop pops a value from the stack
func (s *Stack) Pop() ([]byte, error) {
	if len(s.data) == 0 {
		return nil, ErrStackUnderflow
	}
	value := s.data[len(s.data)-1]
	s.data = s.data[:len(s.data)-1]
	return value, nil
}

// Peek returns the top value without popping it
func (s *Stack) Peek() ([]byte, error) {
	if len(s.data) == 0 {
		return nil, ErrStackUnderflow
	}
	return s.data[len(s.data)-1], nil
}

// Dup duplicates the top stack item
func (s *Stack) Dup() error {
	if len(s.data) == 0 {
		return ErrStackUnderflow
	}
	top := s.data[len(s.data)-1]
	return s.Push(top)
}

// Swap swaps the top two stack items
func (s *Stack) Swap() error {
	if len(s.data) < 2 {
		return ErrStackUnderflow
	}
	n := len(s.data)
	s.data[n-2], s.data[n-1] = s.data[n-1], s.data[n-2]
	return nil
}

// Len returns the current stack size
func (s *Stack) Len() int {
	return len(s.data)
}

// Clear clears the stack
func (s *Stack) Clear() {
	s.data = s.data[:0]
}

// String returns a string representation of the stack
func (s *Stack) String() string {
	if len(s.data) == 0 {
		return "[]"
	}
	result := "["
	for i, val := range s.data {
		if i > 0 {
			result += ", "
		}
		result += fmt.Sprintf("%x", val)
	}
	result += "]"
	return result
}
