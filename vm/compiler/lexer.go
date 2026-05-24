package compiler

import (
	"strings"
	"unicode"
)

// TokenType represents a token type
type TokenType int

const (
	TokenEOF TokenType = iota
	TokenIdent
	TokenNumber
	TokenString
	TokenLParen
	TokenRParen
	TokenLBrace
	TokenRBrace
	TokenColon
	TokenComma
	TokenSemicolon
	TokenKeyword
)

// Token represents a lexical token
type Token struct {
	Type  TokenType
	Value string
	Line  int
	Col   int
}

// Lexer represents the lexer
type Lexer struct {
	input        string
	position     int
	readPosition int
	ch           rune
	line         int
	col          int
}

// NewLexer creates a new lexer
func NewLexer(input string) *Lexer {
	l := &Lexer{
		input: input,
		line:  1,
		col:   0,
	}
	l.readChar()
	return l
}

// readChar reads the next character
func (l *Lexer) readChar() {
	if l.readPosition >= len(l.input) {
		l.ch = 0
	} else {
		l.ch = rune(l.input[l.readPosition])
	}
	l.position = l.readPosition
	l.readPosition++
	l.col++
}

// peekChar peeks at the next character
func (l *Lexer) peekChar() rune {
	if l.readPosition >= len(l.input) {
		return 0
	}
	return rune(l.input[l.readPosition])
}

// NextToken returns the next token
func (l *Lexer) NextToken() Token {
	var tok Token

	l.skipWhitespace()

	switch l.ch {
	case 0:
		tok = Token{Type: TokenEOF, Value: "", Line: l.line, Col: l.col}
	case '(':
		tok = Token{Type: TokenLParen, Value: "(", Line: l.line, Col: l.col}
		l.readChar()
	case ')':
		tok = Token{Type: TokenRParen, Value: ")", Line: l.line, Col: l.col}
		l.readChar()
	case '{':
		tok = Token{Type: TokenLBrace, Value: "{", Line: l.line, Col: l.col}
		l.readChar()
	case '}':
		tok = Token{Type: TokenRBrace, Value: "}", Line: l.line, Col: l.col}
		l.readChar()
	case ':':
		tok = Token{Type: TokenColon, Value: ":", Line: l.line, Col: l.col}
		l.readChar()
	case ',':
		tok = Token{Type: TokenComma, Value: ",", Line: l.line, Col: l.col}
		l.readChar()
	case ';':
		tok = Token{Type: TokenSemicolon, Value: ";", Line: l.line, Col: l.col}
		l.readChar()
	case '"':
		tok = l.readString()
	default:
		if isLetter(l.ch) {
			ident := l.readIdentifier()
			if isKeyword(ident) {
				tok = Token{Type: TokenKeyword, Value: ident, Line: l.line, Col: l.col}
			} else {
				tok = Token{Type: TokenIdent, Value: ident, Line: l.line, Col: l.col}
			}
			return tok
		} else if isDigit(l.ch) {
			num := l.readNumber()
			tok = Token{Type: TokenNumber, Value: num, Line: l.line, Col: l.col}
			return tok
		} else {
			tok = Token{Type: TokenIdent, Value: string(l.ch), Line: l.line, Col: l.col}
			l.readChar()
		}
	}

	return tok
}

// readIdentifier reads an identifier
func (l *Lexer) readIdentifier() string {
	position := l.position
	for isLetter(l.ch) || isDigit(l.ch) {
		l.readChar()
	}
	return l.input[position:l.position]
}

// readNumber reads a number
func (l *Lexer) readNumber() string {
	position := l.position
	for isDigit(l.ch) {
		l.readChar()
	}
	return l.input[position:l.position]
}

// readString reads a string literal
func (l *Lexer) readString() Token {
	position := l.position + 1
	for {
		l.readChar()
		if l.ch == '"' || l.ch == 0 {
			break
		}
		if l.ch == '\n' {
			l.line++
			l.col = 0
		}
	}
	str := l.input[position:l.position]
	l.readChar()
	return Token{Type: TokenString, Value: str, Line: l.line, Col: l.col}
}

// skipWhitespace skips whitespace
func (l *Lexer) skipWhitespace() {
	for l.ch == ' ' || l.ch == '\t' || l.ch == '\n' || l.ch == '\r' {
		if l.ch == '\n' {
			l.line++
			l.col = 0
		}
		l.readChar()
	}
}

// isLetter checks if a character is a letter
func isLetter(ch rune) bool {
	return unicode.IsLetter(ch) || ch == '_'
}

// isDigit checks if a character is a digit
func isDigit(ch rune) bool {
	return unicode.IsDigit(ch)
}

// isKeyword checks if an identifier is a keyword
func isKeyword(ident string) bool {
	keywords := []string{
		"function", "contract", "if", "else", "return",
		"mint", "burn", "transfer", "balance", "sender", "value",
		"push", "pop", "add", "sub", "mul", "div", "mod",
		"store", "load", "call", "revert",
	}
	for _, kw := range keywords {
		if strings.EqualFold(ident, kw) {
			return true
		}
	}
	return false
}
