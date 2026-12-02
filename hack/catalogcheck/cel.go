package main

import (
	"fmt"
	"sync"

	"github.com/google/cel-go/cel"
	"github.com/google/cel-go/ext"
)

var (
	celEnvOnce sync.Once
	celEnv     *cel.Env
	celEnvErr  error
)

// celVariables is the union of variables Faber binds in trigger, preCheck and
// route expressions. Each is dyn so compilation checks syntax and names only.
var celVariables = []string{
	"event", "object", "items", "count", "output", "input",
	"result", "results", "value", "status", "statusCode", "body",
	"alert", "alerts", "flow", "flows", "labels", "annotations", "now",
	"series", "json", "headers", "item", "payload", "pr",
}

func compileCEL(expr string) error {
	celEnvOnce.Do(func() {
		opts := []cel.EnvOption{ext.Strings(), ext.Lists(), ext.Sets()}
		for _, v := range celVariables {
			opts = append(opts, cel.Variable(v, cel.DynType))
		}
		celEnv, celEnvErr = cel.NewEnv(opts...)
	})
	if celEnvErr != nil {
		return celEnvErr
	}
	if _, iss := celEnv.Compile(expr); iss != nil && iss.Err() != nil {
		return fmt.Errorf("%w", iss.Err())
	}
	return nil
}
