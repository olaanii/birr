package vm

import (
	"encoding/binary"
	"errors"
	"math/big"
	"ethiopia-chain/state"
)

var (
	ErrOutOfGas          = errors.New("out of gas")
	ErrInvalidOpcode     = errors.New("invalid opcode")
	ErrInvalidJump       = errors.New("invalid jump destination")
	ErrExecutionReverted = errors.New("execution reverted")
	ErrUnauthorized      = errors.New("unauthorized operation")
)

// Context represents the execution context
type Context struct {
	Caller    [20]byte
	Callee    [20]byte
	Value     *big.Int
	BlockNum  uint64
	Timestamp int64
	Input     []byte
}

// VM represents the virtual machine
type VM struct {
	Stack   *Stack
	Memory  *Memory
	State   *state.StateDB
	GasLeft uint64
	Context Context
}

// NewVM creates a new VM instance
func NewVM(stateDB *state.StateDB, gasLimit uint64, ctx Context) *VM {
	return &VM{
		Stack:   NewStack(),
		Memory:  NewMemory(),
		State:   stateDB,
		GasLeft: gasLimit,
		Context: ctx,
	}
}

// Execute executes bytecode and returns the result
func (vm *VM) Execute(bytecode []byte) ([]byte, error) {
	pc := 0
	for pc < len(bytecode) {
		op := OpCode(bytecode[pc])
		gasCost := GasCost[op]

		if gasCost > vm.GasLeft {
			return nil, ErrOutOfGas
		}

		vm.GasLeft -= gasCost

		switch op {
		case OP_PUSH:
			pc++
			if pc >= len(bytecode) {
				return nil, ErrInvalidOpcode
			}
			size := int(bytecode[pc])
			pc++
			if pc+size > len(bytecode) {
				return nil, ErrInvalidOpcode
			}
			value := bytecode[pc : pc+size]
			if err := vm.Stack.Push(value); err != nil {
				return nil, err
			}
			pc += size

		case OP_POP:
			if _, err := vm.Stack.Pop(); err != nil {
				return nil, err
			}
			pc++

		case OP_DUP:
			if err := vm.Stack.Dup(); err != nil {
				return nil, err
			}
			pc++

		case OP_SWAP:
			if err := vm.Stack.Swap(); err != nil {
				return nil, err
			}
			pc++

		case OP_ADD:
			a, err := vm.Stack.Pop()
			if err != nil {
				return nil, err
			}
			b, err := vm.Stack.Pop()
			if err != nil {
				return nil, err
			}
			result := vm.addBigInts(a, b)
			vm.Stack.Push(result)
			pc++

		case OP_SUB:
			a, err := vm.Stack.Pop()
			if err != nil {
				return nil, err
			}
			b, err := vm.Stack.Pop()
			if err != nil {
				return nil, err
			}
			result := vm.subBigInts(a, b)
			vm.Stack.Push(result)
			pc++

		case OP_MUL:
			a, err := vm.Stack.Pop()
			if err != nil {
				return nil, err
			}
			b, err := vm.Stack.Pop()
			if err != nil {
				return nil, err
			}
			result := vm.mulBigInts(a, b)
			vm.Stack.Push(result)
			pc++

		case OP_DIV:
			a, err := vm.Stack.Pop()
			if err != nil {
				return nil, err
			}
			b, err := vm.Stack.Pop()
			if err != nil {
				return nil, err
			}
			result := vm.divBigInts(a, b)
			vm.Stack.Push(result)
			pc++

		case OP_MOD:
			a, err := vm.Stack.Pop()
			if err != nil {
				return nil, err
			}
			b, err := vm.Stack.Pop()
			if err != nil {
				return nil, err
			}
			result := vm.modBigInts(a, b)
			vm.Stack.Push(result)
			pc++

		case OP_LT:
			a, err := vm.Stack.Pop()
			if err != nil {
				return nil, err
			}
			b, err := vm.Stack.Pop()
			if err != nil {
				return nil, err
			}
			result := vm.compareLT(a, b)
			vm.Stack.Push(result)
			pc++

		case OP_GT:
			a, err := vm.Stack.Pop()
			if err != nil {
				return nil, err
			}
			b, err := vm.Stack.Pop()
			if err != nil {
				return nil, err
			}
			result := vm.compareGT(a, b)
			vm.Stack.Push(result)
			pc++

		case OP_EQ:
			a, err := vm.Stack.Pop()
			if err != nil {
				return nil, err
			}
			b, err := vm.Stack.Pop()
			if err != nil {
				return nil, err
			}
			result := vm.compareEQ(a, b)
			vm.Stack.Push(result)
			pc++

		case OP_STORE:
			key, err := vm.Stack.Pop()
			if err != nil {
				return nil, err
			}
			value, err := vm.Stack.Pop()
			if err != nil {
				return nil, err
			}
			if err := vm.State.SetState(vm.Context.Callee, key, value); err != nil {
				return nil, err
			}
			pc++

		case OP_LOAD:
			key, err := vm.Stack.Pop()
			if err != nil {
				return nil, err
			}
			value, err := vm.State.GetState(vm.Context.Callee, key)
			if err != nil {
				return nil, err
			}
			vm.Stack.Push(value)
			pc++

		case OP_CALL:
			// Simplified call - just push return value
			// In full implementation, this would spawn a new VM context
			pc++

		case OP_RETURN:
			if vm.Stack.Len() > 0 {
				returnValue, _ := vm.Stack.Pop()
				return returnValue, nil
			}
			return []byte{}, nil

		case OP_REVERT:
			return nil, ErrExecutionReverted

		case OP_JUMP:
			dest, err := vm.Stack.Pop()
			if err != nil {
				return nil, err
			}
			newPC := int(binary.BigEndian.Uint32(dest))
			if newPC < 0 || newPC >= len(bytecode) {
				return nil, ErrInvalidJump
			}
			pc = newPC

		case OP_JUMPI:
			dest, err := vm.Stack.Pop()
			if err != nil {
				return nil, err
			}
			condition, err := vm.Stack.Pop()
			if err != nil {
				return nil, err
			}
			if len(condition) > 0 && condition[0] != 0 {
				newPC := int(binary.BigEndian.Uint32(dest))
				if newPC < 0 || newPC >= len(bytecode) {
					return nil, ErrInvalidJump
				}
				pc = newPC
			} else {
				pc++
			}

		case OP_SENDER:
			senderBytes := vm.Context.Caller[:]
			vm.Stack.Push(senderBytes)
			pc++

		case OP_VALUE:
			valueBytes := vm.Context.Value.Bytes()
			vm.Stack.Push(valueBytes)
			pc++

		case OP_BLOCK:
			blockNumBytes := make([]byte, 8)
			binary.BigEndian.PutUint64(blockNumBytes, vm.Context.BlockNum)
			vm.Stack.Push(blockNumBytes)
			pc++

		case OP_TIME:
			timeBytes := make([]byte, 8)
			binary.BigEndian.PutUint64(timeBytes, uint64(vm.Context.Timestamp))
			vm.Stack.Push(timeBytes)
			pc++

		case OP_MINT:
			if !vm.State.HasRole(vm.Context.Caller, state.RoleMinter) {
				return nil, ErrUnauthorized
			}
			to, err := vm.Stack.Pop()
			if err != nil {
				return nil, err
			}
			amountBytes, err := vm.Stack.Pop()
			if err != nil {
				return nil, err
			}
			amount := new(big.Int).SetBytes(amountBytes)
			var toAddr [20]byte
			copy(toAddr[:], to)
			if err := vm.State.MintBIRR(toAddr, amount); err != nil {
				return nil, err
			}
			pc++

		case OP_BURN:
			amountBytes, err := vm.Stack.Pop()
			if err != nil {
				return nil, err
			}
			amount := new(big.Int).SetBytes(amountBytes)
			if err := vm.State.BurnBIRR(vm.Context.Caller, amount); err != nil {
				return nil, err
			}
			pc++

		case OP_BALANCE:
			addrBytes, err := vm.Stack.Pop()
			if err != nil {
				return nil, err
			}
			var addr [20]byte
			copy(addr[:], addrBytes)
			balance, err := vm.State.GetBalance(addr)
			if err != nil {
				return nil, err
			}
			vm.Stack.Push(balance.Bytes())
			pc++

		case OP_TRANSFER:
			toBytes, err := vm.Stack.Pop()
			if err != nil {
				return nil, err
			}
			amountBytes, err := vm.Stack.Pop()
			if err != nil {
				return nil, err
			}
			var toAddr [20]byte
			copy(toAddr[:], toBytes)
			amount := new(big.Int).SetBytes(amountBytes)
			if err := vm.State.TransferETBr(vm.Context.Caller, toAddr, amount); err != nil {
				return nil, err
			}
			pc++

		case OP_STOP:
			return nil, nil

		default:
			return nil, ErrInvalidOpcode
		}
	}

	return nil, nil
}

// Helper functions for big integer operations on byte arrays

func (vm *VM) addBigInts(a, b []byte) []byte {
	intA := new(big.Int).SetBytes(a)
	intB := new(big.Int).SetBytes(b)
	return intA.Add(intA, intB).Bytes()
}

func (vm *VM) subBigInts(a, b []byte) []byte {
	intA := new(big.Int).SetBytes(a)
	intB := new(big.Int).SetBytes(b)
	return intA.Sub(intA, intB).Bytes()
}

func (vm *VM) mulBigInts(a, b []byte) []byte {
	intA := new(big.Int).SetBytes(a)
	intB := new(big.Int).SetBytes(b)
	return intA.Mul(intA, intB).Bytes()
}

func (vm *VM) divBigInts(a, b []byte) []byte {
	intA := new(big.Int).SetBytes(a)
	intB := new(big.Int).SetBytes(b)
	if intB.Sign() == 0 {
		return []byte{0}
	}
	return intA.Div(intA, intB).Bytes()
}

func (vm *VM) modBigInts(a, b []byte) []byte {
	intA := new(big.Int).SetBytes(a)
	intB := new(big.Int).SetBytes(b)
	if intB.Sign() == 0 {
		return []byte{0}
	}
	return intA.Mod(intA, intB).Bytes()
}

func (vm *VM) compareLT(a, b []byte) []byte {
	intA := new(big.Int).SetBytes(a)
	intB := new(big.Int).SetBytes(b)
	if intA.Cmp(intB) < 0 {
		return []byte{1}
	}
	return []byte{0}
}

func (vm *VM) compareGT(a, b []byte) []byte {
	intA := new(big.Int).SetBytes(a)
	intB := new(big.Int).SetBytes(b)
	if intA.Cmp(intB) > 0 {
		return []byte{1}
	}
	return []byte{0}
}

func (vm *VM) compareEQ(a, b []byte) []byte {
	if len(a) != len(b) {
		return []byte{0}
	}
	for i := range a {
		if a[i] != b[i] {
			return []byte{0}
		}
	}
	return []byte{1}
}

// Reset resets the VM state
func (vm *VM) Reset() {
	vm.Stack.Clear()
	vm.Memory.Clear()
}
