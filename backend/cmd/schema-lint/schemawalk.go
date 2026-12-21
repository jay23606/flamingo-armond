package main

import (
	"os"

	"github.com/rotisserie/eris"
	"github.com/vektah/gqlparser/v2"
	"github.com/vektah/gqlparser/v2/ast"
)

type MutationReturn struct {
	Field      string
	ReturnType string
	IsBare     bool
}

// A truncated schema or incorrect -schema path could otherwise let lint pass silently.
func SchemaWalk(schemaPaths []string) ([]MutationReturn, error) {
	sources := make([]*ast.Source, 0, len(schemaPaths))
	for _, p := range schemaPaths {
		raw, err := os.ReadFile(p)
		if err != nil {
			return nil, eris.Wrapf(err, "schemawalk: read %s", p)
		}
		sources = append(sources, &ast.Source{Name: p, Input: string(raw)})
	}

	schema, err := gqlparser.LoadSchema(sources...)
	if err != nil {
		return nil, eris.Wrap(err, "schemawalk: parse schema")
	}

	mutation := schema.Mutation
	if mutation == nil {
		return nil, eris.New("schemawalk: schema has no Mutation type (likely wrong schema path or truncated file)")
	}

	results := make([]MutationReturn, 0, len(mutation.Fields))
	for _, field := range mutation.Fields {
		mr := MutationReturn{
			Field:      field.Name,
			ReturnType: field.Type.String(),
			IsBare:     classifyBare(schema, field.Type),
		}
		results = append(results, mr)
	}
	return results, nil
}

func classifyBare(schema *ast.Schema, t *ast.Type) bool {
	if t.Elem != nil {
		return false
	}
	named := t.NamedType
	if named == "" {
		return false
	}
	def, ok := schema.Types[named]
	if !ok {
		return false
	}
	switch def.Kind {
	case ast.Object:
		return true
	case ast.Interface:
		return true
	default:
		return false
	}
}
