package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/rotisserie/eris"
)

type UsecaseMethod struct {
	File            string
	ReceiverType    string
	Method          string
	EmitsTypedError bool
}

// An incorrect directory could silently disable lint enforcement.
func UsecaseWalk(usecaseDir string) ([]UsecaseMethod, error) {
	if _, err := os.Stat(usecaseDir); err != nil {
		return nil, eris.Wrap(err, "usecasewalk: usecase dir")
	}

	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, usecaseDir, func(info fs.FileInfo) bool {
		name := info.Name()
		return strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go")
	}, 0)
	if err != nil {
		return nil, eris.Wrapf(err, "usecasewalk: parse dir %s", usecaseDir)
	}
	if len(pkgs) == 0 {
		return nil, eris.Errorf("usecasewalk: no Go packages found in %q (likely wrong dir path)", usecaseDir)
	}

	var results []UsecaseMethod
	for _, pkg := range pkgs {
		for filePath, f := range pkg.Files {
			baseName := filepath.Base(filePath)
			for _, decl := range f.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Recv == nil || len(fn.Recv.List) == 0 {
					continue
				}
				recvType := formatReceiverType(fn.Recv.List[0])
				um := UsecaseMethod{
					File:            baseName,
					ReceiverType:    recvType,
					Method:          fn.Name.Name,
					EmitsTypedError: methodEmitsTypedError(fn.Body),
				}
				results = append(results, um)
			}
		}
	}
	return results, nil
}

func formatReceiverType(field *ast.Field) string {
	switch t := field.Type.(type) {
	case *ast.StarExpr:
		if ident, ok := t.X.(*ast.Ident); ok {
			return "*" + ident.Name
		}
	case *ast.Ident:
		return t.Name
	}
	return ""
}

func methodEmitsTypedError(body *ast.BlockStmt) bool {
	if body == nil {
		return false
	}
	emits := false
	ast.Inspect(body, func(n ast.Node) bool {
		if emits {
			return false
		}
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		xIdent, ok := sel.X.(*ast.Ident)
		if !ok || xIdent.Name != "ucerr" {
			return true
		}
		switch sel.Sel.Name {
		case "NewValidationError", "NewForbiddenError", "ErrUnauthenticated":
			emits = true
		}
		return true
	})
	return emits
}
