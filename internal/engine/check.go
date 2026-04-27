package engine

import "context"

// File is a scanned source file made available to deterministic checks.
type File struct {
	Path    string
	Content []byte
	Size    int64
	Skipped bool
	Reason  string
}

// Check is one deterministic audit rule.
type Check interface {
	ID() string
	Agent() string
	Run(ctx context.Context, file File) ([]Finding, error)
}

// CheckFunc adapts a function into a Check.
type CheckFunc struct {
	RuleID string
	Pack   string
	Fn     func(ctx context.Context, file File) ([]Finding, error)
}

func (c CheckFunc) ID() string {
	return c.RuleID
}

func (c CheckFunc) Agent() string {
	return c.Pack
}

func (c CheckFunc) Run(ctx context.Context, file File) ([]Finding, error) {
	return c.Fn(ctx, file)
}
