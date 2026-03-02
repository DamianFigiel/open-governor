package policy

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/open-policy-agent/opa/v1/ast"
	"github.com/open-policy-agent/opa/v1/rego"
	"go.uber.org/zap"
)

type Decision struct {
	Allowed    bool
	Violations []string
}

type Engine struct {
	mu       sync.RWMutex
	modules  map[string]string
	compiler *ast.Compiler
	logger   *zap.Logger
}

func NewEngine(logger *zap.Logger) *Engine {
	return &Engine{
		modules: make(map[string]string),
		logger:  logger,
	}
}

func (e *Engine) LoadPolicy(name string, regoContent string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.modules[name] = regoContent
	return e.recompile()
}

func (e *Engine) RemovePolicy(name string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	delete(e.modules, name)
	return e.recompile()
}

func (e *Engine) recompile() error {
	modules := make(map[string]*ast.Module, len(e.modules))
	for name, content := range e.modules {
		parsed, err := ast.ParseModule(name, content)
		if err != nil {
			return fmt.Errorf("failed to parse policy %s: %w", name, err)
		}
		modules[name] = parsed
	}

	compiler := ast.NewCompiler()
	compiler.Compile(modules)
	if compiler.Failed() {
		return fmt.Errorf("failed to compile policies: %v", compiler.Errors)
	}

	e.compiler = compiler
	return nil
}

func (e *Engine) Evaluate(ctx context.Context, query string, input map[string]interface{}) (*Decision, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if e.compiler == nil {
		return &Decision{Allowed: true}, nil
	}

	r := rego.New(
		rego.Query(query),
		rego.Compiler(e.compiler),
		rego.Input(input),
	)

	rs, err := r.Eval(ctx)
	if err != nil {
		return nil, fmt.Errorf("policy evaluation failed: %w", err)
	}

	if len(rs) == 0 {
		return &Decision{Allowed: true}, nil
	}

	return e.parseResults(rs), nil
}

func (e *Engine) EvaluateAll(ctx context.Context, input map[string]interface{}) (*Decision, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if e.compiler == nil {
		return &Decision{Allowed: true}, nil
	}

	var allViolations []string

	for name := range e.modules {
		pkg := extractPackage(e.modules[name])
		if pkg == "" {
			continue
		}

		denyQuery := fmt.Sprintf("data.%s.deny", pkg)
		r := rego.New(
			rego.Query(denyQuery),
			rego.Compiler(e.compiler),
			rego.Input(input),
		)

		rs, err := r.Eval(ctx)
		if err != nil {
			e.logger.Warn("policy evaluation failed",
				zap.String("policy", name),
				zap.Error(err),
			)
			continue
		}

		for _, result := range rs {
			for _, expr := range result.Expressions {
				if set, ok := expr.Value.([]interface{}); ok {
					for _, v := range set {
						if s, ok := v.(string); ok {
							allViolations = append(allViolations, s)
						}
					}
				}
			}
		}
	}

	return &Decision{
		Allowed:    len(allViolations) == 0,
		Violations: allViolations,
	}, nil
}

func (e *Engine) parseResults(rs rego.ResultSet) *Decision {
	var violations []string

	for _, result := range rs {
		for _, expr := range result.Expressions {
			switch v := expr.Value.(type) {
			case bool:
				if !v {
					violations = append(violations, "policy denied")
				}
			case []interface{}:
				for _, item := range v {
					if s, ok := item.(string); ok {
						violations = append(violations, s)
					}
				}
			}
		}
	}

	return &Decision{
		Allowed:    len(violations) == 0,
		Violations: violations,
	}
}

func extractPackage(regoContent string) string {
	for _, line := range strings.Split(regoContent, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "package ") {
			return strings.TrimPrefix(line, "package ")
		}
	}
	return ""
}
