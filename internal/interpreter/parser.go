package interpreter

import "fmt"

// Parser implements a recursive-descent parser for .galdra specifications.
type Parser struct {
	tokens []Token
	pos    int
}

// Parse lexes and parses .galdra source into an immutable File AST.
func Parse(src string) (*File, error) {
	tokens, err := NewLexer(src).Tokenize()
	if err != nil {
		return nil, err
	}
	p := &Parser{tokens: tokens, pos: 0}
	return p.parseFile()
}

func (p *Parser) parseFile() (*File, error) {
	f := &File{}
	for p.curr().Kind != TokEOF {
		switch p.curr().Kind {
		case TokScript:
			sc, err := p.parseScript()
			if err != nil {
				return nil, err
			}
			f.Scripts = append(f.Scripts, sc)
		case TokPureContainer:
			c, err := p.parseContainer()
			if err != nil {
				return nil, err
			}
			f.Containers = append(f.Containers, c)
		case TokVault, TokDir:
			v, err := p.parseVault()
			if err != nil {
				return nil, err
			}
			f.Vaults = append(f.Vaults, v)
		default:
			return nil, p.syntaxErr("expected script, pure_container, vault, or dir")
		}
	}
	return f, nil
}

func (p *Parser) parseScript() (ScriptDecl, error) {
	tok := p.advance() // consume 'script'
	nameTok, err := p.expect(TokIdent, "expected script name")
	if err != nil {
		return ScriptDecl{}, err
	}
	if _, err := p.expect(TokLParen, "expected '(' after script name"); err != nil {
		return ScriptDecl{}, err
	}

	var params []ParamDecl
	for p.curr().Kind != TokRParen && p.curr().Kind != TokEOF {
		pName, err := p.expect(TokIdent, "expected parameter name")
		if err != nil {
			return ScriptDecl{}, err
		}
		if _, err := p.expect(TokColon, "expected ':' after parameter name"); err != nil {
			return ScriptDecl{}, err
		}
		pType, err := p.expect(TokIdent, "expected parameter type")
		if err != nil {
			return ScriptDecl{}, err
		}
		params = append(params, ParamDecl{
			Name:   pName.Literal,
			Type:   pType.Literal,
			Line:   pName.Line,
			Column: pName.Column,
		})
		if p.curr().Kind == TokComma {
			p.advance()
		} else {
			break
		}
	}
	if _, err := p.expect(TokRParen, "expected ')' after script parameters"); err != nil {
		return ScriptDecl{}, err
	}
	if _, err := p.expect(TokLBrace, "expected '{' to open script body"); err != nil {
		return ScriptDecl{}, err
	}

	sc := ScriptDecl{
		Name:   nameTok.Literal,
		Params: params,
		Line:   tok.Line,
		Column: tok.Column,
	}

	for p.curr().Kind != TokRBrace && p.curr().Kind != TokEOF {
		switch p.curr().Kind {
		case TokPureContainer:
			c, err := p.parseContainer()
			if err != nil {
				return ScriptDecl{}, err
			}
			sc.Containers = append(sc.Containers, c)
		case TokVault, TokDir:
			v, err := p.parseVault()
			if err != nil {
				return ScriptDecl{}, err
			}
			sc.Vaults = append(sc.Vaults, v)
		default:
			return ScriptDecl{}, p.syntaxErr("expected pure_container, vault, or dir inside script")
		}
	}
	if _, err := p.expect(TokRBrace, "expected '}' to close script body"); err != nil {
		return ScriptDecl{}, err
	}
	return sc, nil
}

func (p *Parser) parseContainer() (ContainerDecl, error) {
	tok := p.advance() // consume 'pure_container'
	nameTok, err := p.expectIdentOrString("expected pure_container name")
	if err != nil {
		return ContainerDecl{}, err
	}
	if _, err := p.expect(TokLBrace, "expected '{' to open pure_container"); err != nil {
		return ContainerDecl{}, err
	}

	c := ContainerDecl{
		Name:   nameTok.Literal,
		Line:   tok.Line,
		Column: tok.Column,
	}

	for p.curr().Kind != TokRBrace && p.curr().Kind != TokEOF {
		switch p.curr().Kind {
		case TokVault, TokDir:
			v, err := p.parseVault()
			if err != nil {
				return ContainerDecl{}, err
			}
			c.Vaults = append(c.Vaults, v)
		case TokRequires:
			req, err := p.parseRequires()
			if err != nil {
				return ContainerDecl{}, err
			}
			c.Requires = req
		case TokGate:
			gate, err := p.parseGate()
			if err != nil {
				return ContainerDecl{}, err
			}
			c.Gate = gate
		default:
			return ContainerDecl{}, p.syntaxErr("unexpected directive inside pure_container")
		}
	}
	if _, err := p.expect(TokRBrace, "expected '}' to close pure_container"); err != nil {
		return ContainerDecl{}, err
	}
	return c, nil
}

func (p *Parser) parseVault() (VaultDecl, error) {
	tok := p.advance() // consume 'vault' or 'dir'
	kind := "vault"
	if tok.Kind == TokDir {
		kind = "dir"
	}
	nameTok, err := p.expectIdentOrString("expected " + kind + " name")
	if err != nil {
		return VaultDecl{}, err
	}
	if _, err := p.expect(TokLBrace, "expected '{' to open "+kind); err != nil {
		return VaultDecl{}, err
	}

	v := VaultDecl{
		Name:   nameTok.Literal,
		Kind:   kind,
		Line:   tok.Line,
		Column: tok.Column,
	}

	for p.curr().Kind != TokRBrace && p.curr().Kind != TokEOF {
		switch p.curr().Kind {
		case TokPipeline:
			stages, err := p.parsePipeline()
			if err != nil {
				return VaultDecl{}, err
			}
			v.Pipeline = stages
		case TokSkeleton:
			items, err := p.parseSkeleton()
			if err != nil {
				return VaultDecl{}, err
			}
			v.Skeleton = items
		case TokRequires:
			req, err := p.parseRequires()
			if err != nil {
				return VaultDecl{}, err
			}
			v.Requires = req
		case TokGate:
			gate, err := p.parseGate()
			if err != nil {
				return VaultDecl{}, err
			}
			v.Gate = gate
		case TokFirstLeaf:
			leaf, err := p.parseFirstLeaf()
			if err != nil {
				return VaultDecl{}, err
			}
			v.FirstLeaf = leaf
		default:
			return VaultDecl{}, p.syntaxErr("unexpected directive inside vault")
		}
	}
	if _, err := p.expect(TokRBrace, "expected '}' to close vault"); err != nil {
		return VaultDecl{}, err
	}
	return v, nil
}

func (p *Parser) parsePipeline() ([]string, error) {
	p.advance() // consume 'pipeline'
	if _, err := p.expect(TokColon, "expected ':' after pipeline"); err != nil {
		return nil, err
	}
	first, err := p.expect(TokIdent, "expected pipeline stage identifier")
	if err != nil {
		return nil, err
	}
	stages := []string{first.Literal}
	for p.curr().Kind == TokArrow {
		p.advance()
		next, err := p.expect(TokIdent, "expected pipeline stage identifier after '->'")
		if err != nil {
			return nil, err
		}
		stages = append(stages, next.Literal)
	}
	return stages, nil
}

func (p *Parser) parseSkeleton() ([]string, error) {
	p.advance() // consume 'skeleton'
	if _, err := p.expect(TokColon, "expected ':' after skeleton"); err != nil {
		return nil, err
	}
	if _, err := p.expect(TokLBracket, "expected '[' to open skeleton list"); err != nil {
		return nil, err
	}
	var items []string
	for p.curr().Kind != TokRBracket && p.curr().Kind != TokEOF {
		item, err := p.expect(TokString, "expected string literal in skeleton list")
		if err != nil {
			return nil, err
		}
		items = append(items, item.Literal)
		if p.curr().Kind == TokComma {
			p.advance()
		} else {
			break
		}
	}
	if _, err := p.expect(TokRBracket, "expected ']' to close skeleton list"); err != nil {
		return nil, err
	}
	return items, nil
}

func (p *Parser) parseRequires() (*RequiresExpr, error) {
	tok := p.advance() // consume 'requires'
	if _, err := p.expect(TokColon, "expected ':' after requires"); err != nil {
		return nil, err
	}
	target, err := p.expectIdentOrString("expected dependency target")
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(TokEqEq, "expected '==' in requires expression"); err != nil {
		return nil, err
	}
	state, err := p.expect(TokIdent, "expected state identifier after '=='")
	if err != nil {
		return nil, err
	}
	return &RequiresExpr{
		Target: target.Literal,
		State:  state.Literal,
		Line:   tok.Line,
		Column: tok.Column,
	}, nil
}

func (p *Parser) parseGate() (string, error) {
	p.advance() // consume 'gate'
	if _, err := p.expect(TokColon, "expected ':' after gate"); err != nil {
		return "", err
	}
	gateTok, err := p.expect(TokIdent, "expected gate identifier")
	if err != nil {
		return "", err
	}
	return gateTok.Literal, nil
}

func (p *Parser) parseFirstLeaf() (string, error) {
	p.advance() // consume 'first_leaf'
	if _, err := p.expect(TokColon, "expected ':' after first_leaf"); err != nil {
		return "", err
	}
	leafTok, err := p.expect(TokString, "expected string literal for first_leaf")
	if err != nil {
		return "", err
	}
	return leafTok.Literal, nil
}

func (p *Parser) curr() Token {
	if p.pos >= len(p.tokens) {
		return Token{Kind: TokEOF}
	}
	return p.tokens[p.pos]
}

func (p *Parser) advance() Token {
	tok := p.curr()
	if p.pos < len(p.tokens) {
		p.pos++
	}
	return tok
}

func (p *Parser) expect(kind TokenKind, msg string) (Token, error) {
	if p.curr().Kind != kind {
		return Token{}, p.syntaxErr(fmt.Sprintf("%s (got %q)", msg, p.curr().Literal))
	}
	return p.advance(), nil
}

func (p *Parser) expectIdentOrString(msg string) (Token, error) {
	if p.curr().Kind == TokIdent || p.curr().Kind == TokString {
		return p.advance(), nil
	}
	return Token{}, p.syntaxErr(fmt.Sprintf("%s (got %q)", msg, p.curr().Literal))
}

func (p *Parser) syntaxErr(msg string) error {
	tok := p.curr()
	return &CompileError{
		Reason:  ErrSyntaxInvalid,
		Message: msg,
		Line:    tok.Line,
		Column:  tok.Column,
	}
}
