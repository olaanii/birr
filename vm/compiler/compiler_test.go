package compiler

import (
	"testing"
)

func TestLexer(t *testing.T) {
	input := `function test() {
		push(100);
		add();
		return;
	}`

	lexer := NewLexer(input)
	tokens := []Token{}

	for {
		tok := lexer.NextToken()
		tokens = append(tokens, tok)
		if tok.Type == TokenEOF {
			break
		}
	}

	if len(tokens) == 0 {
		t.Fatal("no tokens generated")
	}

	// Check for function keyword
	if tokens[0].Type != TokenKeyword || tokens[0].Value != "function" {
		t.Fatalf("expected function keyword, got %v", tokens[0])
	}
}

func TestParser(t *testing.T) {
	input := `function test() {
		push(100);
		return;
	}`

	lexer := NewLexer(input)
	parser := NewParser(lexer)
	program, err := parser.Parse()

	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	if program == nil {
		t.Fatal("program is nil")
	}

	if len(program.Functions) != 1 {
		t.Fatalf("expected 1 function, got %d", len(program.Functions))
	}

	if program.Functions[0].Name != "test" {
		t.Fatalf("expected function name 'test', got '%s'", program.Functions[0].Name)
	}
}

func TestCodeGenerator(t *testing.T) {
	input := `function test() {
		push(100);
		return;
	}`

	bytecode, err := Compile(input)
	if err != nil {
		t.Fatalf("compile error: %v", err)
	}

	if len(bytecode) == 0 {
		t.Fatal("no bytecode generated")
	}

	// Check for PUSH opcode
	if bytecode[0] != OP_PUSH {
		t.Fatalf("expected PUSH opcode, got %x", bytecode[0])
	}
}

func TestCompileSimple(t *testing.T) {
	input := `function add_values() {
		push(10);
		push(20);
		add();
		return;
	}`

	bytecode, err := Compile(input)
	if err != nil {
		t.Fatalf("compile error: %v", err)
	}

	if len(bytecode) == 0 {
		t.Fatal("no bytecode generated")
	}

	// Should have: PUSH(10), PUSH(20), ADD, RETURN
	expectedOps := []byte{OP_PUSH, OP_PUSH, OP_ADD, OP_RETURN}
	opIndex := 0

	for _, b := range bytecode {
		if b == expectedOps[opIndex] {
			opIndex++
			if opIndex >= len(expectedOps) {
				break
			}
		}
	}

	if opIndex != len(expectedOps) {
		t.Fatalf("expected opcodes %v, not all found in bytecode", expectedOps)
	}
}
