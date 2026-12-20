package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"unicode"
	"unicode/utf8"

	"github.com/rotisserie/eris"
)

type UsecaseCall struct {
	Selector string
	Method   string
}

type ResolverMapping struct {
	MutationField  string
	ResolverMethod string
	UsecaseCalls   []UsecaseCall
}

type ResolverWalkResult struct {
	Mappings []ResolverMapping
}

func ResolverWalkFiles(resolverPaths []string) (ResolverWalkResult, error) {
	var result ResolverWalkResult

	for _, resolverPath := range resolverPaths {
		fileResult, err := resolverWalkFile(resolverPath)
		if err != nil {
			return ResolverWalkResult{}, err
		}
		result.Mappings = append(result.Mappings, fileResult.Mappings...)
	}

	return result, nil
}

func resolverWalkFile(resolverPath string) (ResolverWalkResult, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, resolverPath, nil, 0)
	if err != nil {
		return ResolverWalkResult{}, eris.Wrapf(err, "resolverwalk: parse %s", resolverPath)
	}

	var result ResolverWalkResult

	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || len(fn.Recv.List) == 0 {
			continue
		}

		recvName, recvType := extractReceiver(fn.Recv.List[0])
		if recvType != "mutationResolver" {
			continue
		}

		methodName := fn.Name.Name
		mapping := ResolverMapping{
			MutationField:  toCamelCase(methodName),
			ResolverMethod: methodName,
			UsecaseCalls:   collectUsecaseCalls(fn.Body, recvName),
		}

		result.Mappings = append(result.Mappings, mapping)
	}

	return result, nil
}

func extractReceiver(field *ast.Field) (varName, typeName string) {
	if len(field.Names) > 0 {
		varName = field.Names[0].Name
	}
	switch t := field.Type.(type) {
	case *ast.StarExpr:
		if ident, ok := t.X.(*ast.Ident); ok {
			typeName = ident.Name
		}
	case *ast.Ident:
		typeName = t.Name
	}
	return
}

// cmp.Diff distinguishes nil from an empty slice.
func collectUsecaseCalls(body *ast.BlockStmt, recvVarName string) []UsecaseCall {
	if body == nil {
		return nil
	}
	var calls []UsecaseCall
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		outer, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		inner, ok := outer.X.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		recvIdent, ok := inner.X.(*ast.Ident)
		if !ok || recvIdent.Name != recvVarName {
			return true
		}
		calls = append(calls, UsecaseCall{
			Selector: inner.Sel.Name,
			Method:   outer.Sel.Name,
		})
		return true
	})
	return calls
}

func toCamelCase(s string) string {
	if s == "" {
		return s
	}
	r, size := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError {
		return s
	}
	return string(unicode.ToLower(r)) + s[size:]
}
