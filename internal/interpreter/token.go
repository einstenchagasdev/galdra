package interpreter

// TokenKind identifies lexical token categories in .galdra source.
type TokenKind string

const (
	TokEOF           TokenKind = "EOF"
	TokIllegal       TokenKind = "ILLEGAL"
	TokIdent         TokenKind = "IDENT"
	TokString        TokenKind = "STRING"
	TokScript        TokenKind = "SCRIPT"
	TokPureContainer TokenKind = "PURE_CONTAINER"
	TokVault         TokenKind = "VAULT"
	TokDir           TokenKind = "DIR"
	TokPipeline      TokenKind = "PIPELINE"
	TokSkeleton      TokenKind = "SKELETON"
	TokRequires      TokenKind = "REQUIRES"
	TokGate          TokenKind = "GATE"
	TokFirstLeaf     TokenKind = "FIRST_LEAF"
	TokLBrace        TokenKind = "{"
	TokRBrace        TokenKind = "}"
	TokLParen        TokenKind = "("
	TokRParen        TokenKind = ")"
	TokLBracket      TokenKind = "["
	TokRBracket      TokenKind = "]"
	TokColon         TokenKind = ":"
	TokComma         TokenKind = ","
	TokArrow         TokenKind = "->"
	TokEqEq          TokenKind = "=="
)

// Token represents a single lexical unit with 1-based source coordinates.
type Token struct {
	Kind    TokenKind
	Literal string
	Line    int
	Column  int
}

var keywords = map[string]TokenKind{
	"script":         TokScript,
	"pure_container": TokPureContainer,
	"vault":          TokVault,
	"dir":            TokDir,
	"pipeline":       TokPipeline,
	"skeleton":       TokSkeleton,
	"requires":       TokRequires,
	"gate":           TokGate,
	"first_leaf":     TokFirstLeaf,
}

func lookupIdent(ident string) TokenKind {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return TokIdent
}
