package ai

import (
	"context"

	"github.com/firebase/genkit/go/genkit"
)

// DefineFlow defines a Genkit flow.
func DefineFlow(name string, fn func(context.Context, interface{}) (interface{}, error)) {
	genkit.DefineFlow(name, fn)
}
