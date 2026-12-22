package interpreter

import (
	"fmt"
	"strings"
	"unicode"
)

// Lexer performs single-pass tokenization of .galdra source with line/column tracking.
type Lexer struct {
	input  []rune
	pos    int
	line   int
	column int
}

// NewLexer creates a Lexer for the given source text.
func NewLexer(src string) *Lexer {
	return &Lexer{
		input:  []rune(src),
		pos:    0,
		line:   1,
		column: 1,
	}
}

// Tokenize scans all tokens until EOF, returning an error on unterminated strings or illegal characters.
func (l *Lexer) Tokenize() ([]Token, error) {
	var tokens []Token
	for {
		tok, err := l.nextToken()
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, tok)
		if tok.Kind == TokEOF {
			break
		}
	}
	return tokens, nil
}

func (l *Lexer) nextToken() (Token, error) {
	l.skipWhitespaceAndComments()
	if l.pos >= len(l.input) {
		return Token{Kind: TokEOF, Line: l.line, Column: l.column}, nil
	}

	line, col := l.line, l.column
	ch := l.input[l.pos]

	switch ch {
	case '{':
		l.advance()
		return Token{Kind: TokLBrace, Literal: "{", Line: line, Column: col}, nil
	case '}':
		l.advance()
		return Token{Kind: TokRBrace, Literal: "}", Line: line, Column: col}, nil
	case '(':
		l.advance()
		return Token{Kind: TokLParen, Literal: "(", Line: line, Column: col}, nil
	case ')':
		l.advance()
		return Token{Kind: TokRParen, Literal: ")", Line: line, Column: col}, nil
	case '[':
		l.advance()
		return Token{Kind: TokLBracket, Literal: "[", Line: line, Column: col}, nil
	case ']':
		l.advance()
		return Token{Kind: TokRBracket, Literal: "]", Line: line, Column: col}, nil
	case ':':
		l.advance()
		return Token{Kind: TokColon, Literal: ":", Line: line, Column: col}, nil
	case ',':
		l.advance()
		return Token{Kind: TokComma, Literal: ",", Line: line, Column: col}, nil
	case '-':
		if l.peek() == '>' {
			l.advance()
			l.advance()
			return Token{Kind: TokArrow, Literal: "->", Line: line, Column: col}, nil
		}
	case '=':
		if l.peek() == '=' {
			l.advance()
			l.advance()
			return Token{Kind: TokEqEq, Literal: "==", Line: line, Column: col}, nil
		}
	case '"':
		lit, err := l.readString(line, col)
		if err != nil {
			return Token{}, err
		}
		return Token{Kind: TokString, Literal: lit, Line: line, Column: col}, nil
	}

	if isIdentStart(ch) {
		ident := l.readIdent()
		return Token{Kind: lookupIdent(ident), Literal: ident, Line: line, Column: col}, nil
	}

	return Token{}, &CompileError{
		Reason:  ErrSyntaxInvalid,
		Message: fmt.Sprintf("unexpected character %q", ch),
		Line:    line,
		Column:  col,
	}
}

func (l *Lexer) skipWhitespaceAndComments() {
	for l.pos < len(l.input) {
		ch := l.input[l.pos]
		if ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' {
			l.advance()
			continue
		}
		if ch == '#' || (ch == '/' && l.peek() == '/') {
			for l.pos < len(l.input) && l.input[l.pos] != '\n' {
				l.advance()
			}
			continue
		}
		break
	}
}

func (l *Lexer) readString(startLine, startCol int) (string, error) {
	l.advance() // consume opening '"'
	var b strings.Builder
	for l.pos < len(l.input) {
		ch := l.input[l.pos]
		if ch == '"' {
			l.advance()
			return b.String(), nil
		}
		if ch == '\n' {
			return "", &CompileError{
				Reason:  ErrSyntaxInvalid,
				Message: "unterminated string literal",
				Line:    startLine,
				Column:  startCol,
			}
		}
		if ch == '\\' && l.pos+1 < len(l.input) {
			l.advance()
			b.WriteRune(l.input[l.pos])
			l.advance()
			continue
		}
		b.WriteRune(ch)
		l.advance()
	}
	return "", &CompileError{
		Reason:  ErrSyntaxInvalid,
		Message: "unterminated string literal",
		Line:    startLine,
		Column:  startCol,
	}
}

func (l *Lexer) readIdent() string {
	start := l.pos
	for l.pos < len(l.input) && isIdentPart(l.input[l.pos]) {
		if l.input[l.pos] == '-' && l.peek() == '>' {
			break
		}
		l.advance()
	}
	return string(l.input[start:l.pos])
}

func (l *Lexer) advance() {
	if l.pos < len(l.input) {
		if l.input[l.pos] == '\n' {
			l.line++
			l.column = 1
		} else {
			l.column++
		}
		l.pos++
	}
}

func (l *Lexer) peek() rune {
	if l.pos+1 >= len(l.input) {
		return 0
	}
	return l.input[l.pos+1]
}

func isIdentStart(ch rune) bool {
	return unicode.IsLetter(ch) || ch == '_'
}

func isIdentPart(ch rune) bool {
	return unicode.IsLetter(ch) || unicode.IsDigit(ch) || ch == '_' || ch == '-'
}
