package interpreter

// ErrorReason defines frozen snake_case error codes emitted on stderr.
type ErrorReason string

const (
	ErrSyntaxInvalid      ErrorReason = "err_syntax_invalid"
	ErrCycleDetected      ErrorReason = "err_cycle_detected"
	ErrUndefinedSymbol    ErrorReason = "err_undefined_symbol"
	ErrInvalidTemplateArg ErrorReason = "err_invalid_template_arg"
	ErrMissingRequiredArg ErrorReason = "err_missing_required_arg"
	ErrBudgetExceeded     ErrorReason = "err_budget_exceeded"
	ErrPathCollision      ErrorReason = "err_path_collision"
)

// CompileError represents a structured diagnostic with source coordinates.
type CompileError struct {
	Reason  ErrorReason `json:"reason"`
	Message string      `json:"message"`
	Line    int         `json:"line"`
	Column  int         `json:"column"`
}

func (e *CompileError) Error() string {
	return e.Message
}

// File is the root AST node for a .galdra specification.
type File struct {
	Scripts    []ScriptDecl    `json:"scripts,omitempty"`
	Containers []ContainerDecl `json:"containers,omitempty"`
	Vaults     []VaultDecl     `json:"vaults,omitempty"`
}

// ParamDecl represents a typed script parameter.
type ParamDecl struct {
	Name   string `json:"name"`
	Type   string `json:"type"`
	Line   int    `json:"-"`
	Column int    `json:"-"`
}

// ScriptDecl represents `script <name>(<params>) { ... }`.
type ScriptDecl struct {
	Name       string          `json:"name"`
	Params     []ParamDecl     `json:"params,omitempty"`
	Containers []ContainerDecl `json:"containers,omitempty"`
	Vaults     []VaultDecl     `json:"vaults,omitempty"`
	Line       int             `json:"-"`
	Column     int             `json:"-"`
}

// ContainerDecl represents `pure_container <name> { ... }`.
type ContainerDecl struct {
	Name     string        `json:"name"`
	Requires *RequiresExpr `json:"requires,omitempty"`
	Gate     string        `json:"gate,omitempty"`
	Vaults   []VaultDecl   `json:"vaults,omitempty"`
	Line     int           `json:"-"`
	Column   int           `json:"-"`
}

// VaultDecl represents `vault <name> { ... }` or `dir <name> { ... }`.
type VaultDecl struct {
	Name      string        `json:"name"`
	Kind      string        `json:"kind,omitempty"`
	Pipeline  []string      `json:"pipeline,omitempty"`
	Skeleton  []string      `json:"skeleton,omitempty"`
	Requires  *RequiresExpr `json:"requires,omitempty"`
	Gate      string        `json:"gate,omitempty"`
	FirstLeaf string        `json:"first_leaf,omitempty"`
	Line      int           `json:"-"`
	Column    int           `json:"-"`
}

// RequiresExpr represents `requires: <target> == <state>`.
type RequiresExpr struct {
	Target string `json:"target"`
	State  string `json:"state"`
	Line   int    `json:"-"`
	Column int    `json:"-"`
}
