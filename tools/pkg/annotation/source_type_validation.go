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
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	core "github.com/longxi-go/gosr/pkg/annotation"
)

const (
	validationPackagePath = "annotation.source"
	validationPackageName = "annotation_source"
)

const (
	invalidTypeReferenceFormat                  = "invalid type reference %q: %w"
	unresolvedTypeReferenceFormat               = "unresolved type reference %s"
	invalidTypeReferenceSelectorMessage         = "invalid type reference selector"
	unresolvedTypeReferenceAliasFormat          = "unresolved type reference alias %s"
	unresolvedOrInaccessibleTypeReferenceFormat = "unresolved or inaccessible type reference %s.%s"
	referenceMustDenoteAGoTypeMessage           = "reference must denote a Go type"
)

// validateReference establishes source visibility without checking the complete
// application. Actual assignability is checked later in the caller's universe.
func (f *SourceFile) validateReference(value core.Value) (core.Value, error) {
	if value.Kind() == core.ListKind {
		items := value.Items()
		for index, item := range items {
			checked, err := f.validateReference(item)
			if err != nil {
				return core.Value{}, err
			}
			items[index] = checked
		}
		return core.List(items...), nil
	}
	reference, ok := value.Reference()
	if !ok {
		return value, nil
	}
	// 1. Validate syntactic type positions and retain declaration references
	// before go/types folds constants or erases source aliases.
	var canonical core.Identity
	parsed, aliases, err := f.normalizedReference(reference.Expression)
	if err != nil {
		return core.Value{}, fmt.Errorf(invalidTypeReferenceFormat, reference.Expression, err)
	}
	locals := make(map[string]bool)
	for _, declaration := range f.ast.Decls {
		gen, ok := declaration.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			locals[spec.(*ast.TypeSpec).Name.Name] = true
		}
	}
	validation := referenceValidation{
		file:       f,
		locals:     locals,
		aliases:    aliases,
		usedLocals: make(map[string]bool),
	}
	if err := validation.expression(parsed); err != nil {
		return core.Value{}, err
	}
	if selector, ok := parsed.(*ast.SelectorExpr); ok {
		alias := selector.X.(*ast.Ident).Name
		path := aliases[alias]
		canonical = core.Identity{
			PackagePath: path,
			Name:        selector.Sel.Name,
		}
	}
	// 2. Load the local universe only when the expression actually uses local
	// declarations; imported-only references need no application type graph.
	universe := types.NewPackage(validationPackagePath, validationPackageName)
	if len(validation.usedLocals) > 0 {
		local, err := f.localTypePackage()
		if err != nil {
			return core.Value{}, err
		}
		universe = local

		for name := range validation.usedLocals {
			object := local.Scope().Lookup(name)
			if object == nil {
				for _, path := range f.dotImports {
					pkg, err := f.compiler.load(path)
					if err != nil {
						return core.Value{}, err
					}
					candidate := pkg.Types.Scope().Lookup(name)
					if candidate != nil && candidate.Exported() {
						object = candidate
						break
					}
				}
			}
			if err := f.compiler.recordSourceObject(object); err != nil {
				return core.Value{}, err
			}
		}
	}
	// 3. Check semantic type intent and retain the resulting type provenance.
	// The original expression spelling remains part of the returned value.
	typ, err := f.ResolveType(f.compiler.ctx, TypeContext{
		Package:    universe,
		Expression: reference.Expression,
	})
	if err != nil {
		return core.Value{}, err
	}
	if err := f.compiler.recordAttributeType(typ); err != nil {
		return core.Value{}, err
	}
	reference.PackagePath = canonical.PackagePath
	reference.Name = canonical.Name
	return core.Reference(reference), nil
}

type referenceValidation struct {
	file       *SourceFile
	locals     map[string]bool
	aliases    map[string]string
	usedLocals map[string]bool
}

func (v referenceValidation) fields(fields *ast.FieldList) error {
	if fields == nil {
		return nil
	}
	for _, field := range fields.List {
		if err := v.expression(field.Type); err != nil {
			return err
		}
	}
	return nil
}

func (v referenceValidation) expression(expression ast.Expr) error {
	switch expression := expression.(type) {
	case *ast.Ident:
		if v.locals[expression.Name] {
			v.usedLocals[expression.Name] = true
			return nil
		}
		if _, ok := types.Universe.Lookup(expression.Name).(*types.TypeName); ok {
			return nil
		}
		found, err := v.file.siblingType(expression.Name)
		if err != nil {
			return err
		}
		if found {
			v.usedLocals[expression.Name] = true
			return nil
		}
		for _, path := range v.file.dotImports {
			pkg, err := v.file.compiler.load(path)
			if err != nil {
				return err
			}
			if object, ok := pkg.Types.Scope().Lookup(expression.Name).(*types.TypeName); ok && object.Exported() {
				return v.file.compiler.recordAttributeType(object.Type())
			}
		}
		return fmt.Errorf(unresolvedTypeReferenceFormat, expression.Name)
	case *ast.SelectorExpr:
		alias, ok := expression.X.(*ast.Ident)
		if !ok {
			return errors.New(invalidTypeReferenceSelectorMessage)
		}
		path := v.aliases[alias.Name]
		if path == "" {
			return fmt.Errorf(unresolvedTypeReferenceAliasFormat, alias.Name)
		}
		pkg, err := v.file.compiler.load(path)
		if err != nil {
			return err
		}
		object := pkg.Types.Scope().Lookup(expression.Sel.Name)
		if _, ok := object.(*types.TypeName); !ok || !object.Exported() {
			return fmt.Errorf(unresolvedOrInaccessibleTypeReferenceFormat, path, expression.Sel.Name)
		}
		if err := v.file.compiler.recordAttributeType(object.Type()); err != nil {
			return err
		}
		return nil
	case *ast.StarExpr:
		return v.expression(expression.X)
	case *ast.ArrayType:

		if expression.Len != nil {
			if err := v.constantExpression(expression.Len); err != nil {
				return err
			}
		}
		return v.expression(expression.Elt)
	case *ast.MapType:
		if err := v.expression(expression.Key); err != nil {
			return err
		}
		return v.expression(expression.Value)
	case *ast.ChanType:
		return v.expression(expression.Value)
	case *ast.FuncType:
		if err := v.fields(expression.Params); err != nil {
			return err
		}
		return v.fields(expression.Results)
	case *ast.StructType:
		return v.fields(expression.Fields)
	case *ast.InterfaceType:
		return v.fields(expression.Methods)
	case *ast.ParenExpr:
		return v.expression(expression.X)
	case *ast.Ellipsis:
		return v.expression(expression.Elt)
	case *ast.IndexExpr:
		if err := v.expression(expression.X); err != nil {
			return err
		}
		return v.expression(expression.Index)
	case *ast.IndexListExpr:
		if err := v.expression(expression.X); err != nil {
			return err
		}
		for _, index := range expression.Indices {
			if err := v.expression(index); err != nil {
				return err
			}
		}
		return nil
	default:
		return errors.New(referenceMustDenoteAGoTypeMessage)
	}
}

// constantExpression retains declaration provenance before CheckExpr folds array
// bounds into go/types lengths. Operators and builtin constants need no sources.
func (v referenceValidation) constantExpression(expression ast.Expr) error {
	var first error
	visitConstant := func(node ast.Node) bool {
		if first != nil {
			return false
		}
		switch node := node.(type) {
		case *ast.BlockStmt:
			return false
		case *ast.SelectorExpr:
			alias, ok := node.X.(*ast.Ident)
			if !ok {
				first = v.constantExpression(node.X)
				return false
			}
			path := v.aliases[alias.Name]
			if path == "" {
				// Member names are not lexical identifiers. Only the base expression
				// determines which declaration supplied this selected value's type.
				first = v.constantExpression(node.X)
				return false
			}
			pkg, err := v.file.compiler.load(path)
			if err != nil {
				first = err
				return false
			}
			switch object := pkg.Types.Scope().Lookup(node.Sel.Name).(type) {
			case *types.Const, *types.Var, *types.Func, *types.TypeName:
				first = v.file.compiler.recordSourceObject(object)
			}
			return false
		case *ast.Ident:
			if types.Universe.Lookup(node.Name) == nil {
				v.usedLocals[node.Name] = true
			}
		}
		return true
	}
	ast.Inspect(expression, visitConstant)
	return first
}
