package compiler

import (
	"encoding/binary"
	"math/big"
)

// CodeGenerator generates bytecode from AST
type CodeGenerator struct {
	bytecode []byte
}

// NewCodeGenerator creates a new code generator
func NewCodeGenerator() *CodeGenerator {
	return &CodeGenerator{
		bytecode: []byte{},
	}
}

// Generate generates bytecode from an AST
func (cg *CodeGenerator) Generate(program *Program) []byte {
	cg.bytecode = []byte{}

	for _, fn := range program.Functions {
		cg.generateFunction(fn)
	}

	return cg.bytecode
}

// generateFunction generates bytecode for a function
func (cg *CodeGenerator) generateFunction(fn *FunctionDecl) {
	for _, stmt := range fn.Body {
		cg.generateStatement(stmt)
	}
}

// generateStatement generates bytecode for a statement
func (cg *CodeGenerator) generateStatement(stmt ASTNode) {
	switch s := stmt.(type) {
	case *FunctionCall:
		cg.generateFunctionCall(s)
	case *ReturnStmt:
		cg.generateReturn(s)
	case *IfStmt:
		cg.generateIf(s)
	case *Literal:
		cg.generateLiteral(s)
	case *Identifier:
		cg.generateIdentifier(s)
	}
}

// generateFunctionCall generates bytecode for a function call
func (cg *CodeGenerator) generateFunctionCall(fc *FunctionCall) {
	// Push arguments in reverse order
	for i := len(fc.Arguments) - 1; i >= 0; i-- {
		cg.generateStatement(fc.Arguments[i])
	}

	// Emit opcode based on function name
	switch fc.Name {
	case "push":
		cg.emitByte(byte(OP_PUSH))
	case "pop":
		cg.emitByte(byte(OP_POP))
	case "add":
		cg.emitByte(byte(OP_ADD))
	case "sub":
		cg.emitByte(byte(OP_SUB))
	case "mul":
		cg.emitByte(byte(OP_MUL))
	case "div":
		cg.emitByte(byte(OP_DIV))
	case "mod":
		cg.emitByte(byte(OP_MOD))
	case "store":
		cg.emitByte(byte(OP_STORE))
	case "load":
		cg.emitByte(byte(OP_LOAD))
	case "mint":
		cg.emitByte(byte(OP_MINT))
	case "burn":
		cg.emitByte(byte(OP_BURN))
	case "transfer":
		cg.emitByte(byte(OP_TRANSFER))
	case "balance":
		cg.emitByte(byte(OP_BALANCE))
	case "sender":
		cg.emitByte(byte(OP_SENDER))
	case "value":
		cg.emitByte(byte(OP_VALUE))
	case "revert":
		cg.emitByte(byte(OP_REVERT))
	}
}

// generateReturn generates bytecode for a return statement
func (cg *CodeGenerator) generateReturn(ret *ReturnStmt) {
	cg.generateStatement(ret.Value)
	cg.emitByte(byte(OP_RETURN))
}

// generateIf generates bytecode for an if statement
func (cg *CodeGenerator) generateIf(ifStmt *IfStmt) {
	// Generate condition
	cg.generateStatement(ifStmt.Condition)

	// Placeholder for jump destination
	jumpPos := len(cg.bytecode)
	cg.emitByte(byte(OP_JUMPI))
	cg.emitBytes([]byte{0, 0, 0, 0}) // Placeholder for destination

	// Generate then block
	for _, stmt := range ifStmt.Then {
		cg.generateStatement(stmt)
	}

	// If there's an else block, add jump over it
	var elseJumpPos int
	if len(ifStmt.Else) > 0 {
		elseJumpPos = len(cg.bytecode)
		cg.emitByte(byte(OP_JUMP))
		cg.emitBytes([]byte{0, 0, 0, 0}) // Placeholder for destination
	}

	// Update jump destination
	thenEnd := len(cg.bytecode)
	dest := make([]byte, 4)
	binary.BigEndian.PutUint32(dest, uint32(thenEnd))
	copy(cg.bytecode[jumpPos+1:jumpPos+5], dest)

	// Generate else block
	if len(ifStmt.Else) > 0 {
		for _, stmt := range ifStmt.Else {
			cg.generateStatement(stmt)
		}

		// Update else jump destination
		elseEnd := len(cg.bytecode)
		elseDest := make([]byte, 4)
		binary.BigEndian.PutUint32(elseDest, uint32(elseEnd))
		copy(cg.bytecode[elseJumpPos+1:elseJumpPos+5], elseDest)
	}
}

// generateLiteral generates bytecode for a literal
func (cg *CodeGenerator) generateLiteral(lit *Literal) {
	cg.emitByte(byte(OP_PUSH))

	// Try to parse as number
	if num, ok := new(big.Int).SetString(lit.Value, 10); ok {
		numBytes := num.Bytes()
		cg.emitByte(byte(len(numBytes)))
		cg.emitBytes(numBytes)
		return
	}

	// Otherwise treat as string
	strBytes := []byte(lit.Value)
	cg.emitByte(byte(len(strBytes)))
	cg.emitBytes(strBytes)
}

// generateIdentifier generates bytecode for an identifier
func (cg *CodeGenerator) generateIdentifier(ident *Identifier) {
	// For now, just push the identifier as a string
	cg.emitByte(byte(OP_PUSH))
	strBytes := []byte(ident.Name)
	cg.emitByte(byte(len(strBytes)))
	cg.emitBytes(strBytes)
}

// emitByte emits a single byte
func (cg *CodeGenerator) emitByte(b byte) {
	cg.bytecode = append(cg.bytecode, b)
}

// emitBytes emits multiple bytes
func (cg *CodeGenerator) emitBytes(bytes []byte) {
	cg.bytecode = append(cg.bytecode, bytes...)
}

// Compile compiles source code to bytecode
func Compile(source string) ([]byte, error) {
	lexer := NewLexer(source)
	parser := NewParser(lexer)
	program, err := parser.Parse()
	if err != nil {
		return nil, err
	}

	generator := NewCodeGenerator()
	return generator.Generate(program), nil
}

// OpCode constants matching the VM opcodes
const (
	OP_PUSH     = 0x01
	OP_POP      = 0x02
	OP_DUP      = 0x03
	OP_SWAP     = 0x04
	OP_ADD      = 0x10
	OP_SUB      = 0x11
	OP_MUL      = 0x12
	OP_DIV      = 0x13
	OP_MOD      = 0x14
	OP_LT       = 0x15
	OP_GT       = 0x16
	OP_EQ       = 0x17
	OP_STORE    = 0x20
	OP_LOAD     = 0x21
	OP_CALL     = 0x30
	OP_RETURN   = 0x31
	OP_REVERT   = 0x32
	OP_JUMP     = 0x33
	OP_JUMPI    = 0x34
	OP_SENDER   = 0x40
	OP_VALUE    = 0x41
	OP_BLOCK    = 0x42
	OP_TIME     = 0x43
	OP_MINT     = 0x50
	OP_BURN     = 0x51
	OP_BALANCE  = 0x52
	OP_TRANSFER = 0x53
	OP_STOP     = 0xFF
)
