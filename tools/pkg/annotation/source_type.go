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
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

const (
	missingTypeContextMessage                       = "type resolution requires caller package type information"
	invalidTypeExpressionFormat                     = "invalid type reference %q: %w"
	typeReferenceAliasConflictsWithIdentifierFormat = "type reference alias conflicts with identifier %s"
	resolveTypeFormat                               = "resolve type %q: %w"
	nonTypeExpressionFormat                         = "reference %q does not denote a type"
)

// TypeContext reuses the caller's checked package universe. Rechecking imported
// named types independently can silently break AssignableTo and Implements.
// Position selects the caller's lexical scope when it has local type names.
type TypeContext struct {
	Package    *types.Package
	Position   token.Pos
	Expression string
}

// ResolveType checks type intent in a detached scope containing the caller's
// original objects and imported packages. Annotation aliases supplement ordinary
// imports without mutating a package or its scopes borrowed from a generator.
// input.Position must belong to input.Package's checked file set when provided;
// use token.NoPos for package-level resolution. ctx must be non-nil.
func (f *SourceFile) ResolveType(ctx context.Context, input TypeContext) (types.Type, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if input.Package == nil {
		return nil, errors.New(missingTypeContextMessage)
	}
	// 1. Flatten visible lexical objects from inner to outer scope, preserving
	// original type identity while giving package-name objects a detached owner.
	scope := types.NewPackage(input.Package.Path(), input.Package.Name())
	objects := make(map[string]types.Object)
	if input.Position.IsValid() {
		if inner := input.Package.Scope().Innermost(input.Position); inner != nil {
			for current := inner; current != nil && current != input.Package.Scope(); current = current.Parent() {
				for _, name := range current.Names() {
					if objects[name] == nil {
						objects[name] = current.Lookup(name)
					}
				}
			}
		}
	}
	for _, name := range input.Package.Scope().Names() {
		if objects[name] == nil {
			objects[name] = input.Package.Scope().Lookup(name)
		}
	}
	for _, object := range objects {
		if imported, ok := object.(*types.PkgName); ok {
			object = types.NewPkgName(imported.Pos(), scope, imported.Name(), imported.Imported())
		}
		scope.Scope().Insert(object)
	}
	// 2. Add only referenced aliases, reusing imports from the caller's universe
	// before loading another package. Conflicting lexical names remain errors.
	parsed, aliases, err := f.normalizedReference(input.Expression)
	if err != nil {
		return nil, fmt.Errorf(invalidTypeExpressionFormat, input.Expression, err)
	}
	used := make(map[string]bool)
	ast.Inspect(parsed, func(node ast.Node) bool {
		if selector, ok := node.(*ast.SelectorExpr); ok {
			if alias, ok := selector.X.(*ast.Ident); ok {
				used[alias.Name] = true
			}
		}
		return true
	})
	for alias := range used {
		path := aliases[alias]
		if path == "" {
			continue
		}
		imported := findImportedPackage(input.Package, path, make(map[*types.Package]bool))
		if imported == nil {
			loaded, err := f.compiler.load(path)
			if err != nil {
				return nil, err
			}
			imported = loaded.Types
		}
		existing := scope.Scope().Lookup(alias)
		if existing != nil {
			packageName, ok := existing.(*types.PkgName)
			if !ok || packageName.Imported().Path() != path {
				return nil, fmt.Errorf(typeReferenceAliasConflictsWithIdentifierFormat, alias)
			}
		} else {
			scope.Scope().Insert(types.NewPkgName(token.NoPos, scope, alias, imported))
		}
	}
	// 3. Expose exported dot-import members without replacing nearer names.
	for _, path := range f.dotImports {
		imported := findImportedPackage(input.Package, path, make(map[*types.Package]bool))
		if imported == nil {
			pkg, err := f.compiler.load(path)
			if err != nil {
				return nil, err
			}
			imported = pkg.Types
		}
		for _, name := range imported.Scope().Names() {
			object := imported.Scope().Lookup(name)
			if !object.Exported() {
				continue
			}
			if existing := scope.Scope().Lookup(name); existing == nil {
				scope.Scope().Insert(object)
			}
		}
	}
	// 4. Let go/types check constant bounds, generic arguments and type intent.
	info := &types.Info{
		Types: make(map[ast.Expr]types.TypeAndValue),
	}
	if err := types.CheckExpr(token.NewFileSet(), scope, token.NoPos, parsed, info); err != nil {
		return nil, fmt.Errorf(resolveTypeFormat, input.Expression, err)
	}
	value := info.Types[parsed]
	if !value.IsType() {
		return nil, fmt.Errorf(nonTypeExpressionFormat, input.Expression)
	}
	return value.Type, nil
}

func findImportedPackage(pkg *types.Package, path string, seen map[*types.Package]bool) *types.Package {
	if pkg.Path() == path {
		return pkg
	}
	if seen[pkg] {
		return nil
	}
	seen[pkg] = true
	for _, imported := range pkg.Imports() {
		if found := findImportedPackage(imported, path, seen); found != nil {
			return found
		}
	}
	return nil
}
