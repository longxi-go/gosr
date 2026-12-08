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
	"errors"
	"go/ast"
	"go/parser"
	"go/types"

	core "github.com/longxi-go/gosr/pkg/annotation"
)

const (
	inaccessibleDefaultTypeMessage = "default type reference contains an inaccessible named type"
)

func (f *SourceFile) canonicalDefault(value core.Value) (core.Value, error) {
	if value.Kind() == core.ListKind {
		items := value.Items()
		for index, item := range items {
			canonical, err := f.canonicalDefault(item)
			if err != nil {
				return core.Value{}, err
			}
			items[index] = canonical
		}
		return core.List(items...), nil
	}
	reference, ok := value.Reference()
	if !ok {
		return value, nil
	}
	// Resolve in the schema declaration's universe before serializing package
	// paths; preserving only a local alias would change meaning at the usage site.
	universe, err := f.localTypePackage()
	if err != nil {
		return core.Value{}, err
	}
	typ, err := f.ResolveType(f.compiler.ctx, TypeContext{
		Package:    universe,
		Expression: reference.Expression,
	})
	if err != nil {
		return core.Value{}, err
	}
	reference.Expression = types.TypeString(typ, func(pkg *types.Package) string {
		return pkg.Path()
	})
	aliases := make(map[string]string)
	canonical := qualifyFullReferences(reference.Expression, aliases)
	expression, err := parser.ParseExpr(canonical)
	if err != nil {
		return core.Value{}, err
	}
	// Composite defaults must also reject private named components, even when
	// the outer type itself has no name.
	var inaccessible bool
	ast.Inspect(expression, func(node ast.Node) bool {
		if selector, ok := node.(*ast.SelectorExpr); ok && !selector.Sel.IsExported() {
			inaccessible = true
		}
		return true
	})
	if inaccessible {
		return core.Value{}, errors.New(inaccessibleDefaultTypeMessage)
	}
	if named, ok := types.Unalias(typ).(*types.Named); ok && named.Obj().Pkg() != nil {
		reference.PackagePath = named.Obj().Pkg().Path()
		reference.Name = named.Obj().Name()
	}
	return core.Reference(reference), nil
}
