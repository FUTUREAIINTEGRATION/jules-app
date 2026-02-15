package executor

import (
	"context"

	"github.com/traefik/yaegi/interp"
	"github.com/traefik/yaegi/stdlib"
)

// Runner is a code runner.	ype Runner struct {
	interp *interp.Interpreter
}

// NewRunner creates a new code runner.
func NewRunner() *Runner {
	interp := interp.New(interp.Options{})
	interp.Use(stdlib.Symbols)

	return &Runner{interp}
}

// Run runs code in the runner.
func (r *Runner) Run(ctx context.Context, code string) (interface{}, error) {
	return r.interp.Eval(code)
}
