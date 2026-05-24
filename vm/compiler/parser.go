package compiler

import (
	"errors"
	"fmt"
)

var (
	ErrSyntaxError = errors.New("syntax error")
)

// ASTNode represents an AST node
type ASTNode interface {
	String() string
}

// Program represents a program
type Program struct {
	Functions []*FunctionDecl
}

func (p *Program) String() string {
	result := "Program:\n"
	for _, fn := range p.Functions {
		result += "  " + fn.String() + "\n"
	}
	return result
}

// FunctionDecl represents a function declaration
type FunctionDecl struct {
	Name   string
	Params []Param
	Body   []ASTNode
}

func (f *FunctionDecl) String() string {
	result := fmt.Sprintf("Function: %s(", f.Name)
	for i, p := range f.Params {
		if i > 0 {
			result += ", "
		}
		result += p.String()
	}
	result += ") {\n"
	for _, stmt := range f.Body {
		result += "    " + stmt.String() + "\n"
	}
	result += "  }"
	return result
}

// Param represents a function parameter
type Param struct {
	Name string
	Type string
}

func (p *Param) String() string {
	return fmt.Sprintf("%s: %s", p.Name, p.Type)
}

// FunctionCall represents a function call
type FunctionCall struct {
	Name      string
	Arguments []ASTNode
}

func (fc *FunctionCall) String() string {
	result := fmt.Sprintf("Call: %s(", fc.Name)
	for i, arg := range fc.Arguments {
		if i > 0 {
			result += ", "
		}
		result += arg.String()
	}
	result += ")"
	return result
}

// Literal represents a literal value
type Literal struct {
	Value string
}

func (l *Literal) String() string {
	return fmt.Sprintf("Literal: %s", l.Value)
}

// Identifier represents an identifier
type Identifier struct {
	Name string
}

func (i *Identifier) String() string {
	return fmt.Sprintf("Ident: %s", i.Name)
}

// ReturnStmt represents a return statement
type ReturnStmt struct {
	Value ASTNode
}

func (r *ReturnStmt) String() string {
	return fmt.Sprintf("Return: %s", r.Value.String())
}

// IfStmt represents an if statement
type IfStmt struct {
	Condition ASTNode
	Then      []ASTNode
	Else      []ASTNode
}

func (i *IfStmt) String() string {
	result := fmt.Sprintf("If: %s {", i.Condition.String())
	for _, stmt := range i.Then {
		result += " " + stmt.String()
	}
	result += " }"
	if len(i.Else) > 0 {
		result += " else {"
		for _, stmt := range i.Else {
			result += " " + stmt.String()
		}
		result += " }"
	}
	return result
}

// Parser represents the parser
type Parser struct {
	lexer        *Lexer
	currentToken Token
	peekToken    Token
}

// NewParser creates a new parser
func NewParser(lexer *Lexer) *Parser {
	p := &Parser{lexer: lexer}
	p.nextToken()
	p.nextToken()
	return p
}

// nextToken advances to the next token
func (p *Parser) nextToken() {
	p.currentToken = p.peekToken
	p.peekToken = p.lexer.NextToken()
}

// Parse parses the input and returns an AST
func (p *Parser) Parse() (*Program, error) {
	program := &Program{
		Functions: []*FunctionDecl{},
	}

	for p.currentToken.Type != TokenEOF {
		if p.currentToken.Type == TokenKeyword && p.currentToken.Value == "function" {
			fn, err := p.parseFunction()
			if err != nil {
				return nil, err
			}
			program.Functions = append(program.Functions, fn)
		} else {
			p.nextToken()
		}
	}

	return program, nil
}

// parseFunction parses a function declaration
func (p *Parser) parseFunction() (*FunctionDecl, error) {
	if !p.expectPeek(TokenKeyword) || p.currentToken.Value != "function" {
		return nil, ErrSyntaxError
	}

	if !p.expectPeek(TokenIdent) {
		return nil, ErrSyntaxError
	}
	name := p.currentToken.Value

	if !p.expectPeek(TokenLParen) {
		return nil, ErrSyntaxError
	}

	params := []Param{}
	for p.currentToken.Type != TokenRParen {
		if p.currentToken.Type != TokenIdent {
			return nil, ErrSyntaxError
		}
		paramName := p.currentToken.Value
		p.nextToken()

		if p.currentToken.Type != TokenColon {
			return nil, ErrSyntaxError
		}
		p.nextToken()

		if p.currentToken.Type != TokenIdent {
			return nil, ErrSyntaxError
		}
		paramType := p.currentToken.Value
		p.nextToken()

		params = append(params, Param{Name: paramName, Type: paramType})

		if p.currentToken.Type == TokenComma {
			p.nextToken()
		}
	}

	if !p.expectPeek(TokenRParen) {
		return nil, ErrSyntaxError
	}

	if !p.expectPeek(TokenLBrace) {
		return nil, ErrSyntaxError
	}

	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}

	return &FunctionDecl{
		Name:   name,
		Params: params,
		Body:   body,
	}, nil
}

// parseBlock parses a block of statements
func (p *Parser) parseBlock() ([]ASTNode, error) {
	statements := []ASTNode{}

	for p.currentToken.Type != TokenRBrace && p.currentToken.Type != TokenEOF {
		stmt, err := p.parseStatement()
		if err != nil {
			return nil, err
		}
		statements = append(statements, stmt)
	}

	if !p.expectPeek(TokenRBrace) {
		return nil, ErrSyntaxError
	}

	return statements, nil
}

// parseStatement parses a statement
func (p *Parser) parseStatement() (ASTNode, error) {
	switch p.currentToken.Value {
	case "return":
		return p.parseReturn()
	case "if":
		return p.parseIf()
	default:
		return p.parseExpression()
	}
}

// parseReturn parses a return statement
func (p *Parser) parseReturn() (*ReturnStmt, error) {
	p.nextToken()

	expr, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if p.currentToken.Type == TokenSemicolon {
		p.nextToken()
	}

	return &ReturnStmt{Value: expr}, nil
}

// parseIf parses an if statement
func (p *Parser) parseIf() (*IfStmt, error) {
	p.nextToken()

	if !p.expectPeek(TokenLParen) {
		return nil, ErrSyntaxError
	}

	condition, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if !p.expectPeek(TokenRParen) {
		return nil, ErrSyntaxError
	}

	if !p.expectPeek(TokenLBrace) {
		return nil, ErrSyntaxError
	}

	thenBlock, err := p.parseBlock()
	if err != nil {
		return nil, err
	}

	var elseBlock []ASTNode
	if p.currentToken.Type == TokenKeyword && p.currentToken.Value == "else" {
		p.nextToken()
		if !p.expectPeek(TokenLBrace) {
			return nil, ErrSyntaxError
		}
		elseBlock, err = p.parseBlock()
		if err != nil {
			return nil, err
		}
	}

	return &IfStmt{
		Condition: condition,
		Then:      thenBlock,
		Else:      elseBlock,
	}, nil
}

// parseExpression parses an expression
func (p *Parser) parseExpression() (ASTNode, error) {
	return p.parseFunctionCall()
}

// parseFunctionCall parses a function call
func (p *Parser) parseFunctionCall() (ASTNode, error) {
	if p.currentToken.Type != TokenIdent {
		return p.parseLiteral()
	}

	name := p.currentToken.Value
	p.nextToken()

	if p.currentToken.Type != TokenLParen {
		return &Identifier{Name: name}, nil
	}

	p.nextToken()

	args := []ASTNode{}
	for p.currentToken.Type != TokenRParen {
		arg, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		args = append(args, arg)

		if p.currentToken.Type == TokenComma {
			p.nextToken()
		}
	}

	if !p.expectPeek(TokenRParen) {
		return nil, ErrSyntaxError
	}

	if p.currentToken.Type == TokenSemicolon {
		p.nextToken()
	}

	return &FunctionCall{
		Name:      name,
		Arguments: args,
	}, nil
}

// parseLiteral parses a literal
func (p *Parser) parseLiteral() (ASTNode, error) {
	if p.currentToken.Type == TokenNumber {
		lit := &Literal{Value: p.currentToken.Value}
		p.nextToken()
		return lit, nil
	}

	if p.currentToken.Type == TokenString {
		lit := &Literal{Value: p.currentToken.Value}
		p.nextToken()
		return lit, nil
	}

	return nil, ErrSyntaxError
}

// expectPeek checks if the next token is of the expected type
func (p *Parser) expectPeek(tokenType TokenType) bool {
	if p.peekToken.Type == tokenType {
		p.nextToken()
		return true
	}
	return false
}

// expectPeekValue checks if the next token has the expected value
func (p *Parser) expectPeekValue(value string) bool {
	if p.peekToken.Value == value {
		p.nextToken()
		return true
	}
	return false
}
