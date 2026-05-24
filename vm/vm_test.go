package vm

import (
	"math/big"
	"testing"
	"ethiopia-chain/state"
	"ethiopia-chain/storage"
)

func TestNewStack(t *testing.T) {
	stack := NewStack()
	if stack == nil {
		t.Fatal("stack is nil")
	}
	if stack.Len() != 0 {
		t.Fatal("stack should be empty")
	}
}

func TestStackPushPop(t *testing.T) {
	stack := NewStack()

	err := stack.Push([]byte{1, 2, 3})
	if err != nil {
		t.Fatalf("push failed: %v", err)
	}

	if stack.Len() != 1 {
		t.Fatalf("stack length: got %d, want 1", stack.Len())
	}

	value, err := stack.Pop()
	if err != nil {
		t.Fatalf("pop failed: %v", err)
	}

	if len(value) != 3 {
		t.Fatalf("value length: got %d, want 3", len(value))
	}
}

func TestStackDup(t *testing.T) {
	stack := NewStack()
	stack.Push([]byte{1, 2, 3})

	err := stack.Dup()
	if err != nil {
		t.Fatalf("dup failed: %v", err)
	}

	if stack.Len() != 2 {
		t.Fatalf("stack length: got %d, want 2", stack.Len())
	}
}

func TestStackSwap(t *testing.T) {
	stack := NewStack()
	stack.Push([]byte{1})
	stack.Push([]byte{2})

	err := stack.Swap()
	if err != nil {
		t.Fatalf("swap failed: %v", err)
	}

	top, _ := stack.Pop()
	if top[0] != 1 {
		t.Fatalf("top value: got %d, want 1", top[0])
	}
}

func TestNewMemory(t *testing.T) {
	memory := NewMemory()
	if memory == nil {
		t.Fatal("memory is nil")
	}
	if memory.Len() != 0 {
		t.Fatal("memory should be empty")
	}
}

func TestMemorySetGet(t *testing.T) {
	memory := NewMemory()

	err := memory.Set(0, []byte{1, 2, 3})
	if err != nil {
		t.Fatalf("set failed: %v", err)
	}

	value, err := memory.Get(0, 3)
	if err != nil {
		t.Fatalf("get failed: %v", err)
	}

	if len(value) != 3 {
		t.Fatalf("value length: got %d, want 3", len(value))
	}
}

func TestNewVM(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	stateDB := state.NewStateDB(db)
	ctx := Context{
		Caller:   [20]byte{1},
		Callee:   [20]byte{2},
		Value:    big.NewInt(0),
		BlockNum: 1,
		Timestamp: 1234567890,
		Input:    []byte{},
	}

	vm := NewVM(stateDB, 1000000, ctx)
	if vm == nil {
		t.Fatal("vm is nil")
	}
	if vm.Stack == nil {
		t.Fatal("vm stack is nil")
	}
	if vm.Memory == nil {
		t.Fatal("vm memory is nil")
	}
	if vm.GasLeft != 1000000 {
		t.Fatalf("gas left: got %d, want 1000000", vm.GasLeft)
	}
}

func TestVMExecutePush(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	stateDB := state.NewStateDB(db)
	ctx := Context{}
	vm := NewVM(stateDB, 1000000, ctx)

	// PUSH 0x03 0x01 0x02 0x03
	bytecode := []byte{0x01, 0x03, 0x01, 0x02, 0x03}

	_, err = vm.Execute(bytecode)
	if err != nil {
		t.Fatalf("execute failed: %v", err)
	}

	if vm.Stack.Len() != 1 {
		t.Fatalf("stack length: got %d, want 1", vm.Stack.Len())
	}
}

func TestVMExecuteAdd(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	stateDB := state.NewStateDB(db)
	ctx := Context{}
	vm := NewVM(stateDB, 1000000, ctx)

	// PUSH 0x01 0x05, PUSH 0x01 0x03, ADD
	bytecode := []byte{0x01, 0x01, 0x05, 0x01, 0x01, 0x03, 0x10}

	_, err = vm.Execute(bytecode)
	if err != nil {
		t.Fatalf("execute failed: %v", err)
	}

	if vm.Stack.Len() != 1 {
		t.Fatalf("stack length: got %d, want 1", vm.Stack.Len())
	}
}

func TestVMExecuteReturn(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	stateDB := state.NewStateDB(db)
	ctx := Context{}
	vm := NewVM(stateDB, 1000000, ctx)

	// PUSH 0x01 0x05, RETURN
	bytecode := []byte{0x01, 0x01, 0x05, 0x31}

	result, err := vm.Execute(bytecode)
	if err != nil {
		t.Fatalf("execute failed: %v", err)
	}

	if len(result) != 1 {
		t.Fatalf("result length: got %d, want 1", len(result))
	}

	if result[0] != 0x05 {
		t.Fatalf("result: got %x, want 0x05", result[0])
	}
}

func TestVMExecuteRevert(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	stateDB := state.NewStateDB(db)
	ctx := Context{}
	vm := NewVM(stateDB, 1000000, ctx)

	// REVERT
	bytecode := []byte{0x32}

	_, err = vm.Execute(bytecode)
	if err != ErrExecutionReverted {
		t.Fatalf("expected ErrExecutionReverted, got %v", err)
	}
}

func TestVMExecuteSender(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	stateDB := state.NewStateDB(db)
	var caller [20]byte
	caller[0] = 0xAB
	ctx := Context{Caller: caller}
	vm := NewVM(stateDB, 1000000, ctx)

	// SENDER
	bytecode := []byte{0x40}

	_, err = vm.Execute(bytecode)
	if err != nil {
		t.Fatalf("execute failed: %v", err)
	}

	if vm.Stack.Len() != 1 {
		t.Fatalf("stack length: got %d, want 1", vm.Stack.Len())
	}

	value, _ := vm.Stack.Pop()
	if value[0] != 0xAB {
		t.Fatalf("sender: got %x, want 0xAB", value[0])
	}
}

func TestVMExecuteOutOfGas(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatalf("failed to open storage: %v", err)
	}
	defer db.Close()

	stateDB := state.NewStateDB(db)
	ctx := Context{}
	vm := NewVM(stateDB, 1, ctx) // Only 1 gas

	// PUSH (costs 3 gas)
	bytecode := []byte{0x01, 0x01, 0x05}

	_, err = vm.Execute(bytecode)
	if err != ErrOutOfGas {
		t.Fatalf("expected ErrOutOfGas, got %v", err)
	}
}

func TestOpCodeNames(t *testing.T) {
	if OpCodeNames(OP_PUSH) != "PUSH" {
		t.Fatalf("opcode name: got %s, want PUSH", OpCodeNames(OP_PUSH))
	}
	if OpCodeNames(OP_ADD) != "ADD" {
		t.Fatalf("opcode name: got %s, want ADD", OpCodeNames(OP_ADD))
	}
	if OpCodeNames(0xFF) != "UNKNOWN" {
		t.Fatalf("opcode name: got %s, want UNKNOWN", OpCodeNames(0xFF))
	}
}
