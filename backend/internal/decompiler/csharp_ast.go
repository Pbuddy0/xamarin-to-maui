package decompiler

import (
	"fmt"
	"strings"

	"github.com/universalforge/backend/internal/ir"
)

type csharpTokenType int

const (
	tokEOF csharpTokenType = iota
	tokIdent
	tokKeyword
	tokLiteral
	tokOperator
	tokPunctuator
	tokString
	tokInterpolatedString
	tokChar
	tokNull
	tokDirective
)

type csharpToken struct {
	typ csharpTokenType
	val string
	pos int
}

type csharpTokenizer struct {
	input string
	pos   int
}

var csharpKeywords = map[string]bool{
	"abstract": true, "as": true, "async": true, "await": true, "base": true,
	"bool": true, "break": true, "byte": true, "case": true, "catch": true,
	"char": true, "checked": true, "class": true, "const": true, "continue": true,
	"decimal": true, "default": true, "delegate": true, "do": true, "double": true,
	"else": true, "enum": true, "explicit": true, "extern": true, "false": true,
	"finally": true, "fixed": true, "float": true, "for": true, "foreach": true,
	"goto": true, "if": true, "implicit": true, "in": true, "int": true,
	"interface": true, "internal": true, "is": true, "lock": true, "long": true,
	"namespace": true, "new": true, "null": true, "object": true, "operator": true,
	"out": true, "override": true, "params": true, "private": true, "protected": true,
	"public": true, "readonly": true, "ref": true, "return": true, "sbyte": true,
	"short": true, "sizeof": true, "stackalloc": true, "static": true, "string": true,
	"struct": true, "switch": true, "this": true, "throw": true, "try": true,
	"typeof": true, "uint": true, "ulong": true, "unchecked": true, "using": true,
	"ushort": true, "var": true, "virtual": true, "void": true, "volatile": true,
	"when": true, "with": true, "yield": true, "not": true,
}

func newCSharpTokenizer(input string) *csharpTokenizer {
	return &csharpTokenizer{input: input}
}

func (t *csharpTokenizer) next() csharpToken {
	for t.pos < len(t.input) {
		ch := t.input[t.pos]

		if ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' {
			t.pos++
			continue
		}

		start := t.pos

		if ch == '/' && t.pos+1 < len(t.input) && t.input[t.pos+1] == '/' {
			t.pos += 2
			for t.pos < len(t.input) && t.input[t.pos] != '\n' {
				t.pos++
			}
			continue
		}
		if ch == '/' && t.pos+1 < len(t.input) && t.input[t.pos+1] == '*' {
			t.pos += 2
			for t.pos+1 < len(t.input) && !(t.input[t.pos] == '*' && t.input[t.pos+1] == '/') {
				t.pos++
			}
			if t.pos+1 < len(t.input) {
				t.pos += 2
			}
			continue
		}

		if ch == '#' {
			t.pos++
			dirStart := t.pos
			for t.pos < len(t.input) && t.input[t.pos] != '\n' {
				t.pos++
			}
			return csharpToken{typ: tokDirective, val: t.input[dirStart:t.pos], pos: start}
		}

		if ch == '$' && t.pos+1 < len(t.input) && t.input[t.pos+1] == '"' {
			t.pos++
			tokStart := t.pos
			if t.pos+2 < len(t.input) && t.input[t.pos+1] == '"' && t.input[t.pos+2] == '"' {
				t.pos += 3
				for t.pos+2 < len(t.input) && !(t.input[t.pos] == '"' && t.input[t.pos+1] == '"' && t.input[t.pos+2] == '"') {
					if t.input[t.pos] == '\\' && t.pos+1 < len(t.input) {
						t.pos += 2
						continue
					}
					t.pos++
				}
				if t.pos+2 < len(t.input) {
					t.pos += 3
				}
				return csharpToken{typ: tokInterpolatedString, val: t.input[tokStart:t.pos], pos: tokStart}
			}
			t.pos++
			for t.pos < len(t.input) && t.input[t.pos] != '"' {
				if t.input[t.pos] == '\\' && t.pos+1 < len(t.input) {
					t.pos += 2
					continue
				}
				t.pos++
			}
			if t.pos < len(t.input) {
				t.pos++
			}
			return csharpToken{typ: tokInterpolatedString, val: t.input[tokStart:t.pos], pos: tokStart}
		}

		if ch == '"' {
			if t.pos+2 < len(t.input) && t.input[t.pos+1] == '"' && t.input[t.pos+2] == '"' {
				t.pos += 3
				for t.pos+2 < len(t.input) && !(t.input[t.pos] == '"' && t.input[t.pos+1] == '"' && t.input[t.pos+2] == '"') {
					if t.input[t.pos] == '\\' && t.pos+1 < len(t.input) {
						t.pos += 2
						continue
					}
					t.pos++
				}
				if t.pos+2 < len(t.input) {
					t.pos += 3
				}
				return csharpToken{typ: tokString, val: t.input[start:t.pos], pos: start}
			}
			t.pos++
			for t.pos < len(t.input) && t.input[t.pos] != '"' {
				if t.input[t.pos] == '\\' && t.pos+1 < len(t.input) {
					t.pos += 2
					continue
				}
				t.pos++
			}
			if t.pos < len(t.input) {
				t.pos++
			}
			return csharpToken{typ: tokString, val: t.input[start:t.pos], pos: start}
		}

		if ch == '\'' && t.pos+1 < len(t.input) && t.input[t.pos+2] == '\'' {
			t.pos += 3
			return csharpToken{typ: tokChar, val: t.input[start:t.pos], pos: start}
		}

		if isDigit(ch) {
			// Hex literal: 0x / 0X prefix followed by hex digits, plus an
			// optional C# integer-size suffix (u, l, ul, lu, etc.).
			if ch == '0' && t.pos+1 < len(t.input) && (t.input[t.pos+1] == 'x' || t.input[t.pos+1] == 'X') {
				t.pos += 2
				for t.pos < len(t.input) {
					c := t.input[t.pos]
					if (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F') {
						t.pos++
					} else {
						break
					}
				}
				for t.pos < len(t.input) {
					c := t.input[t.pos]
					if c == 'u' || c == 'U' || c == 'l' || c == 'L' {
						t.pos++
					} else {
						break
					}
				}
				return csharpToken{typ: tokLiteral, val: t.input[start:t.pos], pos: start}
			}
			t.pos++
			for t.pos < len(t.input) {
				c := t.input[t.pos]
				if isDigit(c) {
					t.pos++
				} else if c == '.' && t.pos+1 < len(t.input) && isDigit(t.input[t.pos+1]) {
					t.pos++
				} else if (c == 'e' || c == 'E') && t.pos+1 < len(t.input) {
					t.pos++
					if t.pos < len(t.input) && (t.input[t.pos] == '+' || t.input[t.pos] == '-') {
						t.pos++
					}
				} else if c == 'f' || c == 'F' || c == 'd' || c == 'D' || c == 'm' || c == 'M' || c == 'u' || c == 'U' || c == 'l' || c == 'L' {
					t.pos++
				} else {
					break
				}
			}
			return csharpToken{typ: tokLiteral, val: t.input[start:t.pos], pos: start}
		}
		// Decimal literal with no leading digit, e.g. `.5`
		if ch == '.' && t.pos+1 < len(t.input) && isDigit(t.input[t.pos+1]) {
			t.pos++
			for t.pos < len(t.input) {
				c := t.input[t.pos]
				if isDigit(c) {
					t.pos++
				} else if c == '.' && t.pos+1 < len(t.input) && isDigit(t.input[t.pos+1]) {
					t.pos++
				} else if (c == 'e' || c == 'E') && t.pos+1 < len(t.input) {
					t.pos++
					if t.pos < len(t.input) && (t.input[t.pos] == '+' || t.input[t.pos] == '-') {
						t.pos++
					}
				} else if c == 'f' || c == 'F' || c == 'd' || c == 'D' || c == 'm' || c == 'M' || c == 'u' || c == 'U' || c == 'l' || c == 'L' {
					t.pos++
				} else {
					break
				}
			}
			return csharpToken{typ: tokLiteral, val: t.input[start:t.pos], pos: start}
		}

		if isIdentStart(ch) {
			t.pos++
			for t.pos < len(t.input) && isIdentPart(t.input[t.pos]) {
				t.pos++
			}
			val := t.input[start:t.pos]
			if csharpKeywords[val] {
				return csharpToken{typ: tokKeyword, val: val, pos: start}
			}
			if val == "null" {
				return csharpToken{typ: tokNull, val: val, pos: start}
			}
			if val == "true" || val == "false" {
				return csharpToken{typ: tokLiteral, val: val, pos: start}
			}
			return csharpToken{typ: tokIdent, val: val, pos: start}
		}

		if ch == '@' && t.pos+1 < len(t.input) && isIdentStart(t.input[t.pos+1]) {
			t.pos++
			for t.pos < len(t.input) && isIdentPart(t.input[t.pos]) {
				t.pos++
			}
			return csharpToken{typ: tokIdent, val: t.input[start+1 : t.pos], pos: start}
		}

		if t.pos+2 < len(t.input) {
			three := t.input[t.pos : t.pos+3]
			switch three {
			case "??=":
				t.pos += 3
				return csharpToken{typ: tokOperator, val: three, pos: start}
			}
		}

		if t.pos+1 < len(t.input) {
			two := t.input[t.pos : t.pos+2]
			switch two {
			case "==", "!=", "<=", ">=", "&&", "||", "++", "--", "->", "=>", "+=", "-=",
				"*=", "/=", "%=", "&=", "|=", "^=", "<<", ">>", "??", "?.", "?[":
				t.pos += 2
				return csharpToken{typ: tokOperator, val: two, pos: start}
			}
		}

		switch ch {
		case '{', '}', '(', ')', '[', ']', ';', ',', ':', '.', '?', '~', '^':
			t.pos++
			return csharpToken{typ: tokPunctuator, val: string(ch), pos: start}
		default:
			if isOperator(ch) {
				t.pos++
				return csharpToken{typ: tokOperator, val: string(ch), pos: start}
			}
			t.pos++
			return csharpToken{typ: tokOperator, val: string(ch), pos: start}
		}
	}
	return csharpToken{typ: tokEOF, val: "", pos: t.pos}
}

func isDigit(ch byte) bool {
	return ch >= '0' && ch <= '9'
}

func isIdentStart(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_'
}

func isIdentPart(ch byte) bool {
	return isIdentStart(ch) || isDigit(ch)
}

func isOperator(ch byte) bool {
	switch ch {
	case '+', '-', '*', '/', '%', '&', '|', '^', '!', '<', '>', '=':
		return true
	}
	return false
}

type csharpParser struct {
	tokens []csharpToken
	pos    int
	depth  int   // Recursive call depth — prevents stack overflow on deeply nested code
	err    error // Set when parser exceeds depth limit, returned to caller
}

const maxParserDepth = 1000 // Hard limit to prevent stack overflow

func newCSharpParser(tokens []csharpToken) *csharpParser {
	return &csharpParser{tokens: tokens, pos: 0, depth: 0}
}

// checkDepth increments the recursion depth and sets p.err if it exceeds the limit.
// Callers should defer a restore of the depth.
func (p *csharpParser) checkDepth() {
	p.depth++
	if p.depth > maxParserDepth {
		p.err = fmt.Errorf("parser: recursion depth exceeded limit of %d (likely deeply nested auto-generated code)", maxParserDepth)
		p.depth--
	}
}

// parseError recovers from a panic and returns the error, or nil if no panic occurred.
func (p *csharpParser) parseError() error {
	if p.err != nil {
		return p.err
	}
	return nil
}

func (p *csharpParser) peek() csharpToken {
	if p.pos < len(p.tokens) {
		return p.tokens[p.pos]
	}
	return csharpToken{typ: tokEOF}
}

func (p *csharpParser) peekAt(offset int) csharpToken {
	idx := p.pos + offset
	if idx < len(p.tokens) {
		return p.tokens[idx]
	}
	return csharpToken{typ: tokEOF}
}

func (p *csharpParser) advance() csharpToken {
	tok := p.peek()
	if p.pos < len(p.tokens) {
		p.pos++
	}
	return tok
}

func (p *csharpParser) expect(val string) bool {
	tok := p.peek()
	if tok.val == val {
		p.pos++
		return true
	}
	return false
}

func tokenizeCSharp(input string) []csharpToken {
	tz := newCSharpTokenizer(input)
	var tokens []csharpToken
	for {
		tok := tz.next()
		if tok.typ == tokEOF {
			break
		}
		tokens = append(tokens, tok)
	}
	return tokens
}

func parseCSharpBlock(body string) (*ir.BlockStmt, error) {
	tokens := tokenizeCSharp(body)
	p := newCSharpParser(tokens)
	stmt := p.parseBlock()
	if p.err != nil {
		return stmt, p.err
	}
	return stmt, nil
}

func (p *csharpParser) parseBlock() *ir.BlockStmt {
	defer func() { p.depth-- }()
	if p.err != nil {
		return nil
	}
	p.checkDepth()
	if p.peek().val == "{" {
		p.advance()
	}
	stmt := &ir.BlockStmt{}
	var conditionalStack []*ir.ConditionalBlockStmt
	for {
		tok := p.peek()
		if tok.typ == tokEOF || tok.val == "}" {
			break
		}
		if tok.val == ";" {
			p.advance()
			continue
		}
		if tok.typ == tokDirective {
			directive := tok.val
			p.advance()
			directive = strings.TrimSpace(directive)
			if strings.HasPrefix(directive, "#if") || strings.HasPrefix(directive, "#elif") {
				cb := &ir.ConditionalBlockStmt{
					Directive: directive,
					Condition: strings.TrimSpace(strings.TrimPrefix(directive, "#if")),
				}
				if idx := strings.Index(directive, " "); idx >= 0 {
					cb.Condition = directive[idx+1:]
				} else {
					cb.Condition = strings.TrimPrefix(strings.TrimPrefix(directive, "#if"), " ")
				}
				conditionalStack = append(conditionalStack, cb)
			} else if strings.HasPrefix(directive, "#else") {
				if len(conditionalStack) > 0 {
					conditionalStack[len(conditionalStack)-1].ElseBody = &ir.BlockStmt{}
				}
			} else if strings.HasPrefix(directive, "#endif") || strings.HasPrefix(directive, "#endregion") || strings.HasPrefix(directive, "#endregion") {
				if len(conditionalStack) > 0 {
					merged := conditionalStack[len(conditionalStack)-1]
					conditionalStack = conditionalStack[:len(conditionalStack)-1]
					if len(conditionalStack) == 0 {
						if merged.Body != nil {
							stmt.Stmts = append(stmt.Stmts, merged)
						}
					}
				}
			}
			continue
		}
		s := p.parseStatement()
		if s != nil {
			// If we're inside a conditional block, add to it
			if len(conditionalStack) > 0 {
				top := conditionalStack[len(conditionalStack)-1]
				if top.Body == nil {
					top.Body = &ir.BlockStmt{}
				}
				top.Body.Stmts = append(top.Body.Stmts, s)
			} else {
				stmt.Stmts = append(stmt.Stmts, s)
			}
		} else {
			p.advance()
		}
	}
	if p.peek().val == "}" {
		p.advance()
	}
	return stmt
}

// parseEmbeddedBlock parses the body of a control-flow construct (if/for/while/...) whose
// braces may be omitted (e.g. "if (x) return;"). Unlike parseBlock it never consumes a
// closing brace that belongs to the *enclosing* scope, so a brace-less body cannot swallow
// the next case label or the enclosing block's "}".
func (p *csharpParser) parseEmbeddedBlock() *ir.BlockStmt {
	if p.peek().val == "{" {
		return p.parseBlock()
	}
	s := p.parseStatement()
	if s == nil {
		return &ir.BlockStmt{}
	}
	if b, ok := s.(*ir.BlockStmt); ok {
		return b
	}
	return &ir.BlockStmt{Stmts: []ir.Stmt{s}}
}

func (p *csharpParser) parseStatement() ir.Stmt {
	defer func() { p.depth-- }()
	if p.err != nil {
		return nil
	}
	p.checkDepth()
	tok := p.peek()

	if tok.val == "{" {
		return p.parseBlock()
	}

	if tok.typ == tokKeyword {
		switch tok.val {
		case "return":
			p.advance()
			expr := p.parseExpression(0)
			p.expect(";")
			return &ir.ReturnStmt{Value: expr}
		case "if":
			return p.parseIf()
		case "for":
			return p.parseFor()
		case "foreach":
			return p.parseForEach()
		case "while":
			return p.parseWhile()
		case "do":
			return p.parseDoWhile()
		case "try":
			return p.parseTryCatch()
		case "switch":
			return p.parseSwitch()
		case "break":
			p.advance()
			p.expect(";")
			return &ir.BreakStmt{}
		case "continue":
			p.advance()
			p.expect(";")
			return &ir.ContinueStmt{}
		case "throw":
			p.advance()
			expr := p.parseExpression(0)
			p.expect(";")
			return &ir.ThrowStmt{Value: expr}
		case "using":
			return p.parseUsing()
		case "lock":
			p.advance()
			p.expect("(")
			expr := p.parseExpression(0)
			p.expect(")")
			body := p.parseEmbeddedBlock()
			return &ir.LockStmt{LockExpr: expr, Body: body}
		case "async":
			p.advance()
			if p.peek().val == "(" {
				return p.parseStatement()
			}
			if p.peek().val == "{" {
				return p.parseBlock()
			}
		}
	}

	if tok.typ == tokKeyword && isCSharpTypeKeyword(tok.val) {
		// Could be a local function declaration: int MyFunc() { ... }
		if p.peekAt(1).typ == tokIdent && p.peekAt(2).val == "(" {
			return p.parseLocalFunction()
		}
		return p.parseVarDecl()
	}

	if tok.typ == tokIdent {
		// Could be a local function: MyType MyFunc() { ... }
		if p.peekAt(1).typ == tokIdent && p.peekAt(2).val == "(" {
			return p.parseLocalFunction()
		}
		if p.peekAt(1).val == "." || p.peekAt(1).val == "(" {
			expr := p.parseExpression(0)
			if expr != nil {
				if p.peek().val == "=" || p.peek().val == "+=" || p.peek().val == "-=" ||
					p.peek().val == "*=" || p.peek().val == "/=" || p.peek().val == "%=" ||
					p.peek().val == "&=" || p.peek().val == "|=" || p.peek().val == "^=" ||
					p.peek().val == "??=" {
					return p.parseAssign(expr)
				}
				p.expect(";")
				return &ir.ExprStmt{Expr: expr}
			}
		}
		if p.peekAt(1).val == "<" {
			return p.parseVarDecl()
		}
		if p.peekAt(1).val == "var" || isCSharpTypeKeyword(p.peek().val) {
			return p.parseVarDecl()
		}
		if p.peekAt(1).val == ":" || p.peekAt(1).val == "," {
			return p.parseVarDecl()
		}
		if p.peekAt(1).typ == tokIdent || (p.peekAt(1).typ == tokKeyword && !csharpKeywords[p.peekAt(1).val]) {
			return p.parseVarDecl()
		}
	}

	if tok.val == "var" {
		return p.parseVarDecl()
	}

	expr := p.parseExpression(0)
	if expr != nil {
		if p.peek().val == "=" || p.peek().val == "+=" || p.peek().val == "-=" ||
			p.peek().val == "*=" || p.peek().val == "/=" || p.peek().val == "%=" ||
			p.peek().val == "&=" || p.peek().val == "|=" || p.peek().val == "^=" ||
			p.peek().val == "??=" {
			return p.parseAssign(expr)
		}
		p.expect(";")
		return &ir.ExprStmt{Expr: expr}
	}
	return nil
}

func isCSharpTypeTok(tok csharpToken) bool {
	if tok.typ == tokKeyword && isCSharpTypeKeyword(tok.val) {
		return true
	}
	if tok.typ == tokIdent {
		return true
	}
	return false
}

func isCSharpTypeKeyword(s string) bool {
	keywords := map[string]bool{
		"int": true, "string": true, "bool": true, "double": true,
		"float": true, "long": true, "byte": true, "short": true,
		"decimal": true, "char": true, "object": true, "void": true,
		"uint": true, "ulong": true, "ushort": true, "sbyte": true,
	}
	return keywords[s]
}

func (p *csharpParser) parseIf() ir.Stmt {
	p.expect("if")
	p.expect("(")
	cond := p.parseExpression(0)
	p.expect(")")
	thenBlock := p.parseEmbeddedBlock()

	var elseBlock *ir.BlockStmt
	if p.peek().val == "else" {
		p.advance()
		if p.peek().val == "if" {
			elseBlock = &ir.BlockStmt{Stmts: []ir.Stmt{p.parseIf()}}
		} else {
			elseBlock = p.parseEmbeddedBlock()
		}
	}

	return &ir.IfStmt{
		Cond: cond,
		Then: thenBlock,
		Else: elseBlock,
	}
}

func (p *csharpParser) parseFor() ir.Stmt {
	p.expect("for")
	p.expect("(")
	var init ir.Stmt
	var cond ir.Expr
	var post ir.Stmt

	if p.peek().val != ";" {
		if isCSharpTypeTok(p.peek()) || p.peek().val == "var" {
			init = p.parseVarDeclNoSemicolon()
		} else {
			init = p.parseExpressionAsStmt()
		}
	}
	p.expect(";")
	if p.peek().val != ")" {
		cond = p.parseExpression(0)
	}
	p.expect(";")
	if p.peek().val != ")" {
		post = p.parseExpressionAsStmt()
	}
	p.expect(")")
	body := p.parseEmbeddedBlock()

	return &ir.ForStmt{
		Init: init,
		Cond: cond,
		Post: post,
		Body: body,
	}
}

func (p *csharpParser) parseVarDeclNoSemicolon() ir.Stmt {
	s := p.parseVarDecl()
	if s != nil {
		if _, ok := s.(*ir.ExprStmt); ok {
			return s
		}
	}
	return s
}

func (p *csharpParser) parseForEach() ir.Stmt {
	p.expect("foreach")
	p.expect("(")
	var varName string
	var varType *ir.TypeRef

	if isCSharpTypeTok(p.peek()) || p.peek().val == "var" {
		if p.peek().val == "var" {
			p.advance()
			varName = p.parseIdentifier()
			varType = ir.TypeAny
		} else {
			typeStr := p.parseTypeString()
			varName = p.parseIdentifier()
			varType = parseCSharpTypeRef(typeStr)
		}
	} else {
		varName = p.parseIdentifier()
	}

	p.expect("in")
	iter := p.parseExpression(0)
	p.expect(")")
	body := p.parseEmbeddedBlock()

	return &ir.ForEachStmt{
		VarName:  varName,
		VarType:  varType,
		Iterable: iter,
		Body:     body,
	}
}

func (p *csharpParser) parseWhile() ir.Stmt {
	p.expect("while")
	p.expect("(")
	cond := p.parseExpression(0)
	p.expect(")")
	body := p.parseEmbeddedBlock()
	return &ir.WhileStmt{Cond: cond, Body: body}
}

func (p *csharpParser) parseDoWhile() ir.Stmt {
	p.expect("do")
	body := p.parseEmbeddedBlock()
	p.expect("while")
	p.expect("(")
	cond := p.parseExpression(0)
	p.expect(")")
	p.expect(";")
	return &ir.DoWhileStmt{Cond: cond, Body: body}
}

func (p *csharpParser) parseTryCatch() ir.Stmt {
	p.expect("try")
	tryBlock := p.parseBlock()

	var catches []*ir.CatchClause
	var finallyBlock *ir.BlockStmt

	for {
		// Skip preprocessor directives (#if/#else/#endif) that split
		// catch clauses across conditional compilation blocks.
		for p.peek().typ == tokDirective {
			p.advance()
		}
		tok := p.peek()
		if tok.val == "catch" {
			p.advance()
			p.expect("(")
			var varName string
			var varType *ir.TypeRef
			if p.peek().val != ")" {
				typeStr := p.parseTypeString()
				varType = parseCSharpTypeRef(typeStr)
				if p.peek().val == " " || (p.peek().typ == tokIdent && !csharpKeywords[p.peek().val]) {
					varName = p.parseIdentifier()
				}
			}
			p.expect(")")

			// Skip directives between catch type and body
			for p.peek().typ == tokDirective {
				p.advance()
			}

			if p.peek().val == "{" {
				catchBody := p.parseBlock()
				catches = append(catches, &ir.CatchClause{
					VarName: varName,
					VarType: varType,
					Body:    catchBody,
				})
			} else {
				// Catch without a body (e.g. inside #if/#else/#endif)
				// Create an empty body so it doesn't break generation.
				catches = append(catches, &ir.CatchClause{
					VarName: varName,
					VarType: varType,
					Body:    &ir.BlockStmt{},
				})
			}
		} else if tok.val == "finally" {
			p.advance()
			finallyBlock = p.parseBlock()
		} else {
			break
		}
	}

	return &ir.TryCatchStmt{
		Try:     tryBlock,
		Catch:   catches,
		Finally: finallyBlock,
	}
}

func (p *csharpParser) parseSwitch() ir.Stmt {
	p.expect("switch")
	p.expect("(")
	val := p.parseExpression(0)
	p.expect(")")
	p.expect("{")

	var cases []*ir.SwitchCase
	for {
		tok := p.peek()
		if tok.typ == tokEOF {
			break
		}
		if tok.val == "}" {
			p.advance()
			break
		}
		if tok.val == "case" {
			p.advance()
			var caseVals []ir.Expr
			for {
				caseVals = append(caseVals, p.parseExpression(0))
				if p.peek().val != "when" && p.peek().val != "," {
					break
				}
				if p.peek().val == "," {
					p.advance()
					continue
				}
				break
			}
			p.expect(":")
			body := p.parseSwitchSection()
			cases = append(cases, &ir.SwitchCase{
				Values: caseVals,
				Body:   body,
			})
		} else if tok.val == "default" {
			p.advance()
			p.expect(":")
			body := p.parseSwitchSection()
			cases = append(cases, &ir.SwitchCase{
				Values:    nil,
				Body:      body,
				IsDefault: true,
			})
		} else {
			p.advance()
		}
	}

	return &ir.SwitchStmt{Value: val, Cases: cases}
}

func (p *csharpParser) parseSwitchSection() *ir.BlockStmt {
	stmt := &ir.BlockStmt{}
	for {
		tok := p.peek()
		if tok.typ == tokEOF || tok.val == "}" || tok.val == "case" || tok.val == "default" {
			break
		}
		if tok.val == ";" {
			p.advance()
			continue
		}
		s := p.parseStatement()
		if s != nil {
			stmt.Stmts = append(stmt.Stmts, s)
		} else {
			p.advance()
		}
	}
	return stmt
}

func (p *csharpParser) parseUsing() ir.Stmt {
	p.expect("using")
	if p.peek().val == "(" {
		p.advance()
		expr := p.parseExpression(0)
		p.expect(")")
		body := p.parseEmbeddedBlock()
		return &ir.UsingStmt{Decl: expr, Body: body}
	}
	if p.peek().val == "var" {
		return p.parseVarDecl()
	}
	p.expect(";")
	return nil
}

func (p *csharpParser) parseVarDecl() ir.Stmt {
	isConst := false

	if p.peek().val == "const" {
		isConst = true
		p.advance()
	}

	typeStr := ""
	if isCSharpTypeKeyword(p.peek().val) || p.peek().typ == tokIdent {
		typeStr = p.parseTypeString()
	} else if p.peek().val == "var" {
		p.advance()
		typeStr = "var"
	}

	if typeStr == "" {
		return nil
	}

	var name string
	if p.peek().val == "(" && typeStr == "var" {
		// Tuple deconstruction: var (a, b) = GetUser()
		p.advance() // consume "("
		var varNames []string
		var varTypes []*ir.TypeRef
		for {
			if p.peek().val == ")" {
				p.advance()
				break
			}
			if p.peek().typ == tokIdent || p.peek().typ == tokKeyword {
				name = p.advance().val
				varNames = append(varNames, name)
				varTypes = append(varTypes, ir.TypeAny)
			}
			if p.peek().val == "," {
				p.advance()
				continue
			}
			if p.peek().val == ")" {
				p.advance()
				break
			}
		}
		var value ir.Expr
		if p.peek().val == "=" {
			p.advance()
			value = p.parseExpression(0)
		}
		p.expect(";")
		return &ir.TupleDeconstructStmt{
			VarNames: varNames,
			VarTypes: varTypes,
			Value:    value,
		}
	}

	if p.peek().typ == tokIdent || p.peek().typ == tokKeyword {
		name = p.advance().val
	}

	var value ir.Expr
	if p.peek().val == "=" {
		p.advance()
		value = p.parseExpression(0)
	}
	p.expect(";")

	var typ *ir.TypeRef
	if typeStr == "var" {
		typ = ir.TypeAny
	} else {
		typ = parseCSharpTypeRef(typeStr)
	}

	return &ir.VarDeclStmt{
		Name:    name,
		Type:    typ,
		Value:   value,
		IsConst: isConst,
	}
}

func (p *csharpParser) parseLocalFunction() *ir.LocalFunctionDecl {
	var retType *ir.TypeRef
	if isCSharpTypeKeyword(p.peek().val) {
		typeStr := p.parseTypeString()
		retType = parseCSharpTypeRef(typeStr)
	} else if p.peek().typ == tokIdent {
		name := p.parseIdentifier()
		retType = parseCSharpTypeRef(name)
	}

	funcName := p.parseIdentifier()
	if funcName == "" {
		return nil
	}

	p.expect("(")
	var paramsList []*ir.ParamDecl
	for p.peek().val != ")" && p.peek().val != "" {
		if p.peek().val == "," {
			p.advance()
			continue
		}
		var paramName string
		var paramType *ir.TypeRef
		typeStr := ""
		if isCSharpTypeKeyword(p.peek().val) || p.peek().typ == tokIdent {
			typeStr = p.parseTypeString()
		} else if p.peek().val == "var" {
			p.advance()
			typeStr = "var"
		}
		if p.peek().typ == tokIdent && p.peek().val != "var" {
			paramName = p.parseIdentifier()
		}
		if typeStr == "var" {
			paramType = ir.TypeAny
		} else {
			paramType = parseCSharpTypeRef(typeStr)
		}
		paramsList = append(paramsList, &ir.ParamDecl{
			Name: paramName,
			Type: paramType,
		})
		if p.peek().val == "," {
			p.advance()
		} else {
			break
		}
	}
	p.expect(")")

	var body *ir.BlockStmt
	if p.peek().val == "{" {
		body = p.parseBlock()
	} else if p.peek().val == "=>" {
		p.advance()
		expr := p.parseExpression(0)
		body = &ir.BlockStmt{Stmts: []ir.Stmt{&ir.ReturnStmt{Value: expr}}}
	}

	return &ir.LocalFunctionDecl{
		Name:       funcName,
		Params:     paramsList,
		ReturnType: retType,
		Body:       body,
	}
}

func (p *csharpParser) parseSwitchExpression(input ir.Expr) *ir.SwitchExpr {
	p.expect("{")
	sw := &ir.SwitchExpr{Value: input, Type: ir.TypeAny}
	for {
		tok := p.peek()
		if tok.typ == tokEOF {
			break
		}
		if tok.val == "}" {
			p.advance()
			break
		}
		if tok.val == "," {
			p.advance()
			continue
		}
		if tok.val == "=>" {
			p.advance()
			continue
		}
		caseVal := p.parseExpression(0)
		if p.peek().val == "=>" {
			p.advance()
		}
		bodyExpr := p.parseExpression(0)
		sw.Cases = append(sw.Cases, &ir.SwitchCase{
			Values: []ir.Expr{caseVal},
			Body:   &ir.BlockStmt{Stmts: []ir.Stmt{&ir.ReturnStmt{Value: bodyExpr}}},
		})
		if p.peek().val == "," {
			p.advance()
		}
	}
	return sw
}

func (p *csharpParser) parseTypeString() string {
	tok := p.peek()
	if tok.typ == tokIdent || (tok.typ == tokKeyword && isCSharpTypeKeyword(tok.val)) {
		typeName := p.advance().val
		// Consume qualified-name segments: `global::Android.Graphics.Color`
		// is tokenized as `global` (`:`) (`:`) `Android` (`.`) `Graphics` ...
		// Keep consuming `.<ident>` and `::<ident>` so fully-qualified type
		// names in catch clauses / `new` expressions parse as a single type.
		for {
			if p.peek().val == "." {
				if p.peekAt(1).typ == tokIdent || p.peekAt(1).typ == tokKeyword {
					p.advance()
					typeName += "." + p.advance().val
					continue
				}
				break
			}
			if p.peek().val == ":" && p.peekAt(1).val == ":" {
				p.advance()
				p.advance()
				if p.peek().typ == tokIdent || p.peek().typ == tokKeyword {
					typeName += "::" + p.advance().val
					continue
				}
				break
			}
			break
		}
		if p.peek().val == "<" {
			p.advance()
			typeName += "<"
			depth := 1
			needClose := true
			for p.pos < len(p.tokens) && depth > 0 {
				if p.peek().val == "<" {
					depth++
					typeName += p.peek().val
					p.advance()
				} else if p.peek().val == ">" {
					depth--
					if depth > 0 {
						typeName += p.peek().val
					}
					p.advance()
				} else if p.peek().val == ">>" {
					p.advance()
					if depth > 1 {
						typeName += ">>"
						depth -= 2
						if depth == 0 {
							needClose = false
						}
					} else {
						typeName += ">"
						depth--
						needClose = false
						p.pos--
					}
				} else {
					typeName += p.peek().val
					p.advance()
				}
			}
			if needClose {
				typeName += ">"
			}
		}
		return typeName
	}
	return ""
}

func (p *csharpParser) parseIdentifier() string {
	tok := p.peek()
	if tok.typ == tokIdent || tok.typ == tokKeyword {
		p.advance()
		return tok.val
	}
	return ""
}

func (p *csharpParser) parseExpression(minPrec int) ir.Expr {
	defer func() { p.depth-- }()
	if p.err != nil {
		return nil
	}
	p.checkDepth()
	// LINQ query expression: from <type>? <var> in <source> [where <cond>] select <proj>
	// Lookahead for "from <ident> in" or "from <type> <ident> in" so "from" as a plain
	// identifier (e.g. a variable named "from") is not misparsed.
	if p.peek().val == "from" {
		if (p.peekAt(1).typ == tokIdent && p.peekAt(2).val == "in") ||
			(p.peekAt(1).typ == tokIdent && p.peekAt(2).typ == tokIdent && p.peekAt(3).val == "in") {
			return p.parseQueryExpr()
		}
	}
	left := p.parseUnary()
	if left == nil {
		return nil
	}

	for {
		op := p.peek()
		if op.typ == tokEOF || op.val == ";" || op.val == ")" || op.val == "}" || op.val == "," {
			break
		}

		// Handle switch expression: expr switch { pattern => value, ... }
		if op.typ == tokKeyword && op.val == "switch" {
			p.advance()
			if p.peek().val == "{" {
				left = p.parseSwitchExpression(left)
				continue
			}
		}

		if op.val == "=>" {
			p.advance()
			lambda := &ir.LambdaExpr{IsShort: true}
			if ident, ok := left.(*ir.Ident); ok {
				lambda.Params = []*ir.ParamDecl{{Name: ident.Name, Type: ir.TypeAny}}
			} else if call, ok := left.(*ir.CallExpr); ok && call.Method == "" {
				lambda.Params = make([]*ir.ParamDecl, 0, len(call.Args))
				for _, arg := range call.Args {
					if id, ok := arg.(*ir.Ident); ok {
						lambda.Params = append(lambda.Params, &ir.ParamDecl{Name: id.Name, Type: ir.TypeAny})
					}
				}
			}
			// Check for block-bodied lambda: x => { return x + 1; }
			if p.peek().val == "{" {
				lambda.IsShort = false
				lambda.Body = p.parseBlock()
			} else {
				lambdaBody := p.parseExpression(0)
				lambda.Body = &ir.BlockStmt{Stmts: []ir.Stmt{&ir.ReturnStmt{Value: lambdaBody}}}
			}
			left = lambda
			continue
		}

		if op.val == "." {
			p.advance()
			ident := p.parseIdentifier()
			if ident == "" {
				break
			}
			left = &ir.MemberExpr{
				Receiver: left,
				Member:   ident,
			}
			if p.peek().val == "<" {
				left = p.parseGenericMethodArgs(left)
			}
			continue
		}
		// Qualified-alias (global::) member access in expression context, e.g.
		// `global::Android.Graphics.Color`. Two colons, so a single ternary ':'
		// or switch-label ':' is unaffected.
		if op.val == ":" && p.peekAt(1).val == ":" {
			p.advance()
			p.advance()
			ident := p.parseIdentifier()
			if ident == "" {
				break
			}
			left = &ir.MemberExpr{
				Receiver: left,
				Member:   ident,
				IsAlias:  true,
			}
			continue
		}
		if op.val == "?." {
			p.advance()
			ident := p.parseIdentifier()
			if ident == "" {
				break
			}
			left = &ir.MemberExpr{
				Receiver:   left,
				Member:     ident,
				IsOptional: true,
			}
			if p.peek().val == "<" {
				left = p.parseGenericMethodArgs(left)
			}
			continue
		}
		if op.val == "[" {
			p.advance()
			idx := p.parseExpression(0)
			p.expect("]")
			left = &ir.IndexExpr{Receiver: left, Index: idx}
			continue
		}
		if op.val == "?[" {
			p.advance()
			idx := p.parseExpression(0)
			p.expect("]")
			left = &ir.IndexExpr{Receiver: left, Index: idx, IsOptional: true}
			continue
		}
		if op.val == "(" {
			left = p.parseCallArgs(left)
			continue
		}
		if op.val == "<" && left != nil {
			if _, ok := left.(*ir.MemberExpr); ok {
				left = p.parseGenericMethodArgs(left)
				continue
			}
		}

		// Handle "await" as postfix/prefix
		if op.typ == tokKeyword && op.val == "await" {
			p.advance()
			expr := p.parseUnary()
			left = &ir.UnaryExpr{Op: "await", Operand: expr, IsPrefix: true}
			continue
		}

		// Ternary conditional: <condition> ? <true> : <false>
		// A bare '?' punctuator here (not '??', '?.', or '?[') is the ternary
		// operator. Guard against the empty '?: ' null-coalescing form.
		// Ternary binds looser than every binary operator (precedence 0), so
		// only consume it at the top level of the current parse (minPrec == 0);
		// otherwise `a == null ? b : c` would group as `a == (null ? b : c)`.
		if minPrec == 0 && op.typ == tokPunctuator && op.val == "?" && p.peekAt(1).val != ":" {
			p.advance()
			trueBranch := p.parseExpression(0)
			p.expect(":")
			falseBranch := p.parseExpression(0)
			left = &ir.ConditionalExpr{Condition: left, TrueBranch: trueBranch, FalseBranch: falseBranch}
			continue
		}

		prec := csharpOpPrecedence(op.val)
		if prec == 0 || prec < minPrec {
			break
		}

		p.advance()
		right := p.parseExpression(prec + 1)
		if right == nil {
			break
		}

		switch op.val {
		case "&&":
			left = &ir.BinaryExpr{Op: "&&", Left: left, Right: right}
		case "||":
			left = &ir.BinaryExpr{Op: "||", Left: left, Right: right}
		case "==", "!=", "<", ">", "<=", ">=":
			left = &ir.BinaryExpr{Op: op.val, Left: left, Right: right}
		case "+", "-", "*", "/", "%":
			left = &ir.BinaryExpr{Op: op.val, Left: left, Right: right}
		case "&", "|", "^":
			left = &ir.BinaryExpr{Op: op.val, Left: left, Right: right}
		case "??":
			left = &ir.ConditionalExpr{
				Condition:   left,
				TrueBranch:  left,
				FalseBranch: right,
			}
		case "is":
			typeName := rightToString(right)
			var varName string
			// Handle "is not" pattern: x is not null, x is not Foo
			if typeName == "not" || (p.peek().val == "not") {
				if typeName == "not" {
					// right was parsed as "not" ident, advance and parse actual type
					_ = p.parseExpression(0)
				} else {
					p.advance() // consume "not"
				}
				if p.peek().val == "null" {
					p.advance()
					// x is not null → !(x is null) → x != null
					left = &ir.UnaryExpr{
						Op:       "!",
						IsPrefix: true,
						Operand: &ir.IsExpr{
							Expr:       left,
							TargetType: parseCSharpTypeRef("null"),
						},
					}
				} else {
					right2 := p.parseExpression(prec + 1)
					typeName = rightToString(right2)
					if p.peek().typ == tokIdent || p.peek().typ == tokKeyword {
						varName = p.parseIdentifier()
					}
					left = &ir.IsExpr{
						Expr:       left,
						TargetType: parseCSharpTypeRef(typeName),
						VarName:    varName,
						IsNegated:  true,
					}
				}
			} else {
				if p.peek().typ == tokIdent || p.peek().typ == tokKeyword {
					varName = p.parseIdentifier()
				}
				left = &ir.IsExpr{Expr: left, TargetType: parseCSharpTypeRef(typeName), VarName: varName}
			}
		case "as":
			left = &ir.TypeCastExpr{Expr: left, TargetType: parseCSharpTypeRef(rightToString(right)), IsSafe: true}
		default:
			left = &ir.BinaryExpr{Op: op.val, Left: left, Right: right}
		}
	}

	return left
}

func rightToString(r ir.Expr) string {
	if ident, ok := r.(*ir.Ident); ok {
		return ident.Name
	}
	if lit, ok := r.(*ir.Literal); ok {
		return lit.Value
	}
	return ""
}

// parseQueryExpr parses a LINQ query expression:
//
//	from <type>? <var> in <source> [where <cond>] [select <proj>]
//
// The "from" keyword has already been consumed by the caller's lookahead;
// this function consumes the rest of the query up to and including the
// select projection.
func (p *csharpParser) parseQueryExpr() ir.Expr {
	defer func() { p.depth-- }()
	if p.err != nil {
		return nil
	}
	p.checkDepth()
	q := &ir.QueryExpr{}

	p.advance() // consume "from"

	// Optional explicit type: "from Order o in ..." vs "from o in ..."
	// parseTypeString consumes a single ident; if the next token is "in"
	// then the consumed ident was actually the range variable (no type).
	savePos := p.pos
	typeStr := p.parseTypeString()
	if typeStr != "" && p.peek().val != "in" {
		q.VarType = parseCSharpTypeRef(typeStr)
	} else {
		p.pos = savePos
	}

	q.VarName = p.parseIdentifier()
	if q.VarName == "" {
		p.err = fmt.Errorf("query expression: expected range variable name after 'from'")
		return nil
	}
	if !p.expect("in") {
		p.err = fmt.Errorf("query expression: expected 'in' after range variable %q", q.VarName)
		return nil
	}
	q.Source = p.parseExpression(0)
	if q.Source == nil {
		p.err = fmt.Errorf("query expression: expected source expression after 'in'")
		return nil
	}

	// Optional where and orderby clauses, in any order (both are contextual
	// keywords tokenized as tokIdent; loop until the select clause).
	for {
		switch {
		case p.peek().val == "where":
			p.advance()
			q.Where = p.parseExpression(0)
			if q.Where == nil {
				p.err = fmt.Errorf("query expression: expected condition after 'where'")
				return nil
			}
		case p.peek().val == "orderby":
			p.advance()
			for {
				key := p.parseExpression(0)
				if key == nil {
					p.err = fmt.Errorf("query expression: expected key after 'orderby'")
					return nil
				}
				ob := &ir.QueryOrderBy{Key: key}
				if p.peek().val == "descending" {
					p.advance()
					ob.Descending = true
				} else if p.peek().val == "ascending" {
					p.advance()
				}
				q.OrderBy = append(q.OrderBy, ob)
				if p.peek().val == "," {
					p.advance()
					continue
				}
				break
			}
		default:
			goto clausesDone
		}
	}
clausesDone:

	if !p.expect("select") {
		p.err = fmt.Errorf("query expression: expected 'select' clause")
		return nil
	}
	q.Select = p.parseExpression(0)
	if q.Select == nil {
		p.err = fmt.Errorf("query expression: expected projection after 'select'")
		return nil
	}

	return q
}

func (p *csharpParser) parseCallArgs(receiver ir.Expr) ir.Expr {
	if ue, ok := receiver.(*ir.UnaryExpr); ok {
		inner := p.parseCallArgs(ue.Operand)
		return &ir.UnaryExpr{Op: ue.Op, Operand: inner, IsPrefix: true}
	}

	p.expect("(")

	typeArgs := pendingTypeArgs
	pendingTypeArgs = nil
	args := p.parseArgList()
	p.expect(")")

	methodName := ""
	var recv ir.Expr = receiver

	if ident, ok := receiver.(*ir.Ident); ok {
		methodName = ident.Name
		recv = nil
	} else if me, ok := receiver.(*ir.MemberExpr); ok {
		methodName = me.Member
		recv = me.Receiver
	}

	return &ir.CallExpr{
		Receiver: recv,
		Method:   methodName,
		Args:     args,
		TypeArgs: typeArgs,
		IsNew:    false,
	}
}

func (p *csharpParser) parseGenericMethodArgs(receiver ir.Expr) ir.Expr {
	p.expect("<")
	var typeArgs []*ir.TypeRef
	depth := 1
	for {
		if p.peek().typ == tokEOF {
			break
		}
		if p.peek().val == "<" {
			depth++
			p.advance()
			continue
		}
		if p.peek().val == ">" {
			depth--
			if depth == 0 {
				p.advance()
				break
			}
			p.advance()
			continue
		}
		if p.peek().val == "," && depth == 1 {
			p.advance()
			continue
		}
		typeStr := p.parseTypeString()
		if typeStr != "" {
			typeArgs = append(typeArgs, parseCSharpTypeRef(typeStr))
		} else {
			p.advance()
		}
	}

	pendingTypeArgs = typeArgs
	return receiver
}

var pendingTypeArgs []*ir.TypeRef

func (p *csharpParser) parseArgList() []ir.Expr {
	var args []ir.Expr
	for {
		if p.peek().val == ")" || p.peek().typ == tokEOF {
			break
		}
		if p.peek().val == "," {
			p.advance()
			continue
		}

		if p.peek().typ == tokIdent && p.peekAt(1).val == ":" {
			name := p.parseIdentifier()
			p.expect(":")
			val := p.parseExpression(0)
			args = append(args, &ir.NamedArgExpr{Name: name, Value: val})
		} else if p.peek().typ == tokKeyword && (p.peek().val == "out" || p.peek().val == "ref") {
			modifier := p.advance().val
			arg := p.parseExpression(0)
			if arg != nil {
				args = append(args, &ir.UnaryExpr{Op: modifier, Operand: arg, IsPrefix: true})
			}
		} else {
			arg := p.parseExpression(0)
			if arg != nil {
				args = append(args, arg)
			} else {
				p.advance()
			}
		}
	}
	return args
}

func (p *csharpParser) parseExpressionAsStmt() ir.Stmt {
	expr := p.parseExpression(0)
	if expr != nil {
		p.expect(";")
		return &ir.ExprStmt{Expr: expr}
	}
	return nil
}

func (p *csharpParser) tryParseLambdaParams() ([]*ir.ParamDecl, bool) {
	savePos := p.pos
	if p.peek().val == ")" {
		p.advance()
		return nil, true
	}
	var params []*ir.ParamDecl
	for {
		var words []string
		var lastWasIdent bool
		lastWasIdent = false
		for p.peek().typ == tokIdent || p.peek().typ == tokKeyword || p.peek().val == "." {
			lastWasIdent = p.peek().typ == tokIdent
			words = append(words, p.advance().val)
		}
		if len(words) == 0 || !lastWasIdent {
			p.pos = savePos
			return nil, false
		}
		nm := words[len(words)-1]
		var t *ir.TypeRef
		if len(words) > 1 {
			t = parseCSharpTypeRef(strings.Join(words[:len(words)-1], ""))
		}
		params = append(params, &ir.ParamDecl{Name: nm, Type: t})
		if p.peek().val == "," {
			p.advance()
			continue
		}
		if p.peek().val == ")" {
			p.advance()
			return params, true
		}
		p.pos = savePos
		return nil, false
	}
}

func (p *csharpParser) parseAssign(target ir.Expr) ir.Stmt {
	op := p.advance().val
	value := p.parseExpression(0)
	// Fold chained, right-associative assignments so that
	// `a = b = c = d` parses as a single statement whose value is the
	// `(b = (c = d))` expression, instead of fragmenting into
	// `a = b` / `= ; d` errors when a call-site or `string.Empty`-like
	// member access is involved.
	for {
		nop := p.peek()
		isAssignOp := nop.val == "=" ||
			(nop.val == "+=" || nop.val == "-=" || nop.val == "*=" ||
				nop.val == "/=" || nop.val == "%=" || nop.val == "&=" ||
				nop.val == "|=" || nop.val == "^=" || nop.val == "??=")
		if !isAssignOp {
			break
		}
		n := p.advance().val
		nv := p.parseExpression(0)
		value = &ir.BinaryExpr{Op: n, Left: value, Right: nv}
	}
	p.expect(";")

	innerOp := ""
	if op == "??=" {
		innerOp = "??"
	} else if len(op) > 1 && op[1] == '=' {
		innerOp = string(op[0])
	}

	return &ir.AssignStmt{Target: target, Value: value, Op: op, InnerOp: innerOp}
}

func (p *csharpParser) parseUnary() ir.Expr {
	defer func() { p.depth-- }()
	if p.err != nil {
		return nil
	}
	p.checkDepth()
	tok := p.peek()

	if tok.typ == tokKeyword && tok.val == "new" {
		p.advance()
		typeName := p.parseTypeString()

		// Array creation with empty rank, e.g. `new[] { "a", "b" }` or
		// `new string[] { "a" }`. A sized rank (`new int[5]`) is consumed
		// and discarded — only the elements matter for code generation.
		if p.peek().val == "[" {
			for {
				if p.peek().val != "[" {
					break
				}
				p.advance()
				for p.peek().val != "]" && p.peek().typ != tokEOF {
					p.advance()
				}
				p.expect("]")
			}
			if p.peek().val == "{" {
				return &ir.CallExpr{
					Receiver: &ir.Ident{Name: typeName},
					Method:   "",
					Args:     nil,
					IsNew:    true,
					SeqInit:  p.parseCollectionElements(),
				}
			}
		}

		var objInit map[string]ir.Expr
		if p.peek().val == "{" {
			objInit = p.parseObjectInitializer()
		}

		var args []ir.Expr
		if p.peek().val == "(" {
			p.advance()
			args = p.parseArgList()
			p.expect(")")
		}

		if p.peek().val == "{" && objInit == nil {
			p.parseBlock()
		}

		return &ir.CallExpr{
			Receiver:   &ir.Ident{Name: typeName},
			Method:     "",
			Args:       args,
			IsNew:      true,
			ObjectInit: objInit,
		}
	}

	if tok.typ == tokKeyword && tok.val == "await" {
		p.advance()
		expr := p.parseUnary()
		return &ir.UnaryExpr{Op: "await", Operand: expr, IsPrefix: true}
	}

	if tok.typ == tokOperator {
		switch tok.val {
		case "!":
			p.advance()
			return &ir.UnaryExpr{Op: "!", Operand: p.parseUnary(), IsPrefix: true}
		case "-":
			p.advance()
			return &ir.UnaryExpr{Op: "-", Operand: p.parseUnary(), IsPrefix: true}
		case "+":
			p.advance()
			return &ir.UnaryExpr{Op: "+", Operand: p.parseUnary(), IsPrefix: true}
		case "~":
			p.advance()
			return &ir.UnaryExpr{Op: "~", Operand: p.parseUnary(), IsPrefix: true}
		}
	}

	if tok.val == "(" {
		p.advance()
		savePos := p.pos
		if params, ok := p.tryParseLambdaParams(); ok {
			if p.peek().val == "=>" {
				p.advance()
				var body *ir.BlockStmt
				if p.peek().val == "{" {
					body = p.parseBlock()
				} else {
					body = &ir.BlockStmt{Stmts: []ir.Stmt{&ir.ReturnStmt{Value: p.parseExpression(0)}}}
				}
				return &ir.LambdaExpr{Params: params, Body: body}
			}
			p.pos = savePos
		}
		if p.peek().val == ")" {
			p.advance()
			if p.peek().val == "=>" {
				p.advance()
				body := p.parseExpression(0)
				return &ir.LambdaExpr{
					Params:  nil,
					IsShort: true,
					Body:    &ir.BlockStmt{Stmts: []ir.Stmt{&ir.ReturnStmt{Value: body}}},
				}
			}
			p.pos = savePos
			expr := p.parseExpression(0)
			p.expect(")")
			return expr
		} else {
			typeStr := p.parseTypeString()
			if typeStr != "" && p.peek().val == ")" {
				p.advance()
				if p.peek().val == "=>" {
					p.advance()
					body := p.parseExpression(0)
					return &ir.LambdaExpr{
						Params:  []*ir.ParamDecl{{Name: "", Type: parseCSharpTypeRef(typeStr)}},
						IsShort: true,
						Body:    &ir.BlockStmt{Stmts: []ir.Stmt{&ir.ReturnStmt{Value: body}}},
					}
				}
				inner := p.parseUnary()
				return &ir.TypeCastExpr{TargetType: parseCSharpTypeRef(typeStr), Expr: inner}
			}
			p.pos = savePos
		}
		expr := p.parseExpression(0)
		p.expect(")")
		return expr
	}

	if tok.typ == tokLiteral {
		p.advance()
		return &ir.Literal{Kind: litKindFromValue(tok.val), Value: tok.val}
	}

	if tok.typ == tokNull {
		p.advance()
		return &ir.Literal{Kind: ir.LitNull, Value: "null"}
	}

	if tok.typ == tokString {
		p.advance()
		val := tok.val
		if len(val) >= 2 && val[0] == '"' && val[len(val)-1] == '"' {
			val = val[1 : len(val)-1]
		}
		return &ir.Literal{Kind: ir.LitString, Value: sanitizeString(val)}
	}

	if tok.typ == tokInterpolatedString {
		p.advance()
		return &ir.Literal{Kind: ir.LitString, Value: tok.val}
	}

	if tok.typ == tokChar {
		p.advance()
		val := tok.val
		if len(val) >= 2 && val[0] == '\'' && val[len(val)-1] == '\'' {
			val = val[1 : len(val)-1]
		}
		return &ir.Literal{Kind: ir.LitString, Value: sanitizeString(val)}
	}

	if tok.typ == tokIdent || tok.typ == tokKeyword {
		name := p.advance().val
		if name == "this" {
			return &ir.Ident{Name: "this", IsThis: true}
		}
		if name == "base" {
			return &ir.Ident{Name: "base", IsSuper: true}
		}
		if name == "true" {
			return &ir.Literal{Kind: ir.LitBool, Value: "true"}
		}
		if name == "false" {
			return &ir.Literal{Kind: ir.LitBool, Value: "false"}
		}
		if name == "null" {
			return &ir.Literal{Kind: ir.LitNull, Value: "null"}
		}
		return &ir.Ident{Name: name}
	}

	return nil
}

func (p *csharpParser) parseObjectInitializer() map[string]ir.Expr {
	if p.peek().val != "{" {
		return nil
	}
	p.advance()
	result := make(map[string]ir.Expr)
	for {
		if p.peek().typ == tokEOF || p.peek().val == "}" {
			p.advance()
			break
		}
		if p.peek().val == "," {
			p.advance()
			continue
		}
		if p.peek().typ != tokIdent {
			p.advance()
			continue
		}
		key := p.advance().val
		if p.peek().val == "=" {
			p.advance()
		} else if p.peek().val == ":" {
			p.advance()
		}
		val := p.parseExpression(0)
		// Collection initializer value, e.g. `Children = { label, Menu }`.
		if val == nil && p.peek().val == "{" {
			val = &ir.CollectionInitExpr{Elements: p.parseCollectionElements()}
		}
		result[key] = val
		if p.peek().val == "," {
			p.advance()
		} else if p.peek().val == "}" {
			p.advance()
			break
		}
	}
	return result
}

// parseCollectionElements parses `{ e1, e2, ... }` — a C# collection
// initializer body. Both the object-initializer value form
// (`Children = { label, Menu }`) and the array-creation form
// (`new[] { "a", "b" }`) use this.
func (p *csharpParser) parseCollectionElements() []ir.Expr {
	p.expect("{")
	var elems []ir.Expr
	for {
		if p.peek().typ == tokEOF || p.peek().val == "}" {
			break
		}
		if p.peek().val == "," {
			p.advance()
			continue
		}
		e := p.parseExpression(0)
		if e == nil {
			p.advance()
			continue
		}
		elems = append(elems, e)
	}
	p.expect("}")
	return elems
}

func csharpOpPrecedence(op string) int {
	switch op {
	case "||":
		return 1
	case "&&":
		return 2
	case "==", "!=", "is", "as", "<", ">", "<=", ">=":
		return 3
	case "+", "-":
		return 4
	case "*", "/", "%":
		return 5
	case "^":
		return 6
	case "&", "|":
		return 7
	case "<<", ">>":
		// Shift operators bind tighter than bitwise (&/|/^) so that
		// `(hex >> offset) & 0xFF` groups as `((hex >> offset) & 0xFF)`.
		return 8
	case "=":
		return 0
	case "+=", "-=", "*=", "/=", "%=", "&=", "|=", "^=", "<<=", ">>=", "??=":
		return 0
	case "??":
		return 0
	default:
		return 0
	}
}

func litKindFromValue(s string) ir.LiteralKind {
	if strings.HasPrefix(s, `"`) {
		return ir.LitString
	}
	if strings.HasPrefix(s, "0x") || strings.HasPrefix(s, "0X") {
		return ir.LitInt
	}
	if strings.ContainsAny(s, "fFdM") {
		return ir.LitFloat
	}
	if strings.ContainsAny(s, ".") {
		return ir.LitFloat
	}
	return ir.LitInt
}

func sanitizeString(s string) string {
	return strings.ReplaceAll(s, `\"`, `"`)
}
