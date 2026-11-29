// Copyright © 2026-present the longxi-go/gosr authors. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package annotation

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/packages"
)

// declarationExpressions selects static type provenance at declaration
// boundaries. Executable function bodies never contribute to this graph.
func declarationExpressions(pkg *packages.Package, object types.Object) []ast.Expr {
	for _, syntax := range pkg.Syntax {
		for _, declaration := range syntax.Decls {
			if expressions := sourceDeclarationExpressions(pkg.TypesInfo, declaration, object); len(expressions) > 0 {
				return expressions
			}
		}
	}
	return nil
}

func sourceDeclarationExpressions(info *types.Info, declaration ast.Decl, object types.Object) []ast.Expr {
	switch declaration := declaration.(type) {
	case *ast.FuncDecl:
		if info.Defs[declaration.Name] == object {
			return []ast.Expr{declaration.Type}
		}
	case *ast.GenDecl:
		return generalDeclarationExpressions(info, declaration, object)
	}
	return nil
}

func generalDeclarationExpressions(info *types.Info, declaration *ast.GenDecl, object types.Object) []ast.Expr {
	var inherited []ast.Expr
	for _, spec := range declaration.Specs {
		switch spec := spec.(type) {
		case *ast.TypeSpec:
			if info.Defs[spec.Name] == object {
				return typeDeclarationExpressions(spec)
			}
		case *ast.ValueSpec:
			// An omitted const initializer repeats both the previous expressions and
			// their explicit type; each source reference remains semantically consulted.
			if declaration.Tok == token.CONST && len(spec.Values) > 0 {
				inherited = append([]ast.Expr(nil), spec.Values...)
				if spec.Type != nil {
					inherited = append(inherited, spec.Type)
				}
			}
			index := declaredValueIndex(info, spec, object)
			if index < 0 {
				continue
			}
			if declaration.Tok == token.CONST {
				return inherited
			}
			if declaration.Tok == token.VAR {
				return variableDeclarationExpressions(spec, index)
			}
		}
	}
	return nil
}

func typeDeclarationExpressions(spec *ast.TypeSpec) []ast.Expr {
	expressions := []ast.Expr{spec.Type}
	if spec.TypeParams != nil {
		for _, parameter := range spec.TypeParams.List {
			expressions = append(expressions, parameter.Type)
		}
	}
	return expressions
}

func declaredValueIndex(info *types.Info, spec *ast.ValueSpec, object types.Object) int {
	for index, name := range spec.Names {
		if info.Defs[name] == object {
			return index
		}
	}
	return -1
}

func variableDeclarationExpressions(spec *ast.ValueSpec, index int) []ast.Expr {
	// Explicit variable types determine static shape independently of runtime
	// initializers. Inferred variables retain only the relevant inference input.
	if spec.Type != nil {
		return []ast.Expr{spec.Type}
	}
	if len(spec.Values) == len(spec.Names) {
		return []ast.Expr{spec.Values[index]}
	}
	return spec.Values
}
