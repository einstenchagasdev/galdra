// Package draft is a reusable structured-text suggestion and [Y/n/e] confirmation engine.
package draft

// Request carries deterministic facts for a suggestion.
type Request struct {
	Kind    string            // e.g. "commit", "submit", "release"
	Context map[string]string // structured deterministic facts
}

// Provider produces a suggested text; future AI-backed providers plug in here.
type Provider interface {
	Suggest(req Request) (string, error)
}

// FuncProvider adapts a plain function into a Provider.
type FuncProvider func(Request) (string, error)

// Suggest implements Provider.
func (f FuncProvider) Suggest(r Request) (string, error) { return f(r) }
