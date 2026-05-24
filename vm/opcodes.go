package vm

// OpCode represents a VM opcode
type OpCode byte

const (
	OP_PUSH   OpCode = 0x01 // Push value onto stack
	OP_POP    OpCode = 0x02 // Pop value from stack
	OP_DUP    OpCode = 0x03 // Duplicate top stack item
	OP_SWAP   OpCode = 0x04 // Swap top two stack items
	OP_ADD    OpCode = 0x10 // Add top two stack values
	OP_SUB    OpCode = 0x11 // Subtract top two stack values
	OP_MUL    OpCode = 0x12 // Multiply top two stack values
	OP_DIV    OpCode = 0x13 // Divide top two stack values
	OP_MOD    OpCode = 0x14 // Modulo of top two stack values
	OP_LT     OpCode = 0x15 // Less than comparison
	OP_GT     OpCode = 0x16 // Greater than comparison
	OP_EQ     OpCode = 0x17 // Equal comparison
	OP_STORE  OpCode = 0x20 // Store to contract state
	OP_LOAD   OpCode = 0x21 // Load from contract state
	OP_CALL   OpCode = 0x30 // Call another contract
	OP_RETURN OpCode = 0x31 // Return from contract
	OP_REVERT OpCode = 0x32 // Revert execution
	OP_JUMP   OpCode = 0x33 // Unconditional jump
	OP_JUMPI  OpCode = 0x34 // Conditional jump
	OP_SENDER OpCode = 0x40 // Push msg.sender onto stack
	OP_VALUE  OpCode = 0x41 // Push msg.value onto stack
	OP_BLOCK  OpCode = 0x42 // Push block number onto stack
	OP_TIME   OpCode = 0x43 // Push block timestamp onto stack
	OP_MINT   OpCode = 0x50 // BIRR-specific: restricted opcode
	OP_BURN   OpCode = 0x51 // BIRR-specific: restricted opcode
	OP_BALANCE OpCode = 0x52 // Get balance of address
	OP_TRANSFER OpCode = 0x53 // Transfer tokens
	OP_STOP   OpCode = 0xFF // Stop execution
)

// GasCost defines gas costs for each opcode
var GasCost = map[OpCode]uint64{
	OP_PUSH:    3,
	OP_POP:     2,
	OP_DUP:     3,
	OP_SWAP:    3,
	OP_ADD:     3,
	OP_SUB:     3,
	OP_MUL:     5,
	OP_DIV:     5,
	OP_MOD:     5,
	OP_LT:      3,
	OP_GT:      3,
	OP_EQ:      3,
	OP_STORE:   20000,
	OP_LOAD:    20000,
	OP_CALL:    700,
	OP_RETURN:  0,
	OP_REVERT:  0,
	OP_JUMP:    8,
	OP_JUMPI:   10,
	OP_SENDER:  2,
	OP_VALUE:   2,
	OP_BLOCK:   2,
	OP_TIME:    2,
	OP_MINT:    50000,
	OP_BURN:    50000,
	OP_BALANCE: 400,
	OP_TRANSFER: 10000,
	OP_STOP:    0,
}

// OpCodeNames returns the name of an opcode for debugging
func OpCodeNames(op OpCode) string {
	switch op {
	case OP_PUSH:
		return "PUSH"
	case OP_POP:
		return "POP"
	case OP_DUP:
		return "DUP"
	case OP_SWAP:
		return "SWAP"
	case OP_ADD:
		return "ADD"
	case OP_SUB:
		return "SUB"
	case OP_MUL:
		return "MUL"
	case OP_DIV:
		return "DIV"
	case OP_MOD:
		return "MOD"
	case OP_LT:
		return "LT"
	case OP_GT:
		return "GT"
	case OP_EQ:
		return "EQ"
	case OP_STORE:
		return "STORE"
	case OP_LOAD:
		return "LOAD"
	case OP_CALL:
		return "CALL"
	case OP_RETURN:
		return "RETURN"
	case OP_REVERT:
		return "REVERT"
	case OP_JUMP:
		return "JUMP"
	case OP_JUMPI:
		return "JUMPI"
	case OP_SENDER:
		return "SENDER"
	case OP_VALUE:
		return "VALUE"
	case OP_BLOCK:
		return "BLOCK"
	case OP_TIME:
		return "TIME"
	case OP_MINT:
		return "MINT"
	case OP_BURN:
		return "BURN"
	case OP_BALANCE:
		return "BALANCE"
	case OP_TRANSFER:
		return "TRANSFER"
	case OP_STOP:
		return "STOP"
	default:
		return "UNKNOWN"
	}
}
