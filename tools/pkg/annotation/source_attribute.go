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
	"github.com/longxi-go/gosr/pkg/annotation/meta"
)

const (
	invalidAttributeFieldMessage         = "schema attributes must be individual exported fields; embedding does not inherit attributes"
	missingAttributeMetadataMessage      = "schema field requires exactly one Attribute annotation"
	unknownAttributeOptionPrefix         = "unknown Attribute option "
	invalidAttributeNameMessage          = "Attribute requires an explicit name"
	invalidOptionalAttributeMessage      = "Attribute optional must be true or false"
	invalidDefaultMessage                = "invalid default: "
	unsupportedSchemaScalarTypeFormat    = "unsupported schema scalar type %s"
	nestedAttributeListMessage           = "schema attributes cannot contain nested lists"
	unsupportedSchemaAttributeTypeFormat = "unsupported schema attribute type %s"
)

func (f *SourceFile) compileAttribute(field *ast.Field, fieldType types.Type, sizes types.Sizes) (core.Attribute, error) {
	result := core.Attribute{
		Position: f.position(field.Pos()),
	}
	// 1. Require one explicit exported field and one Attribute metadata entry.
	if len(field.Names) != 1 || !field.Names[0].IsExported() {
		return result, f.problem(field.Pos(), invalidAttributeFieldMessage)
	}
	metadata, err := f.metadata(field.Doc)
	if err != nil {
		return result, err
	}
	if len(metadata) != 1 || metadata[0].name != meta.AttributeName {
		return result, f.problem(field.Pos(), missingAttributeMetadataMessage)
	}
	values := metadata[0].arguments
	for name := range values {
		if name != meta.NameAttribute && name != meta.OptionalAttribute && name != meta.DefaultAttribute {
			return result, f.problem(field.Pos(), unknownAttributeOptionPrefix+name)
		}
	}
	result.Name, err = stringLiteral(values[meta.NameAttribute], false)
	if err != nil || (!token.IsIdentifier(result.Name) && !token.Lookup(result.Name).IsKeyword()) {
		return result, f.problem(field.Pos(), invalidAttributeNameMessage)
	}
	if text, ok := values[meta.OptionalAttribute]; ok {
		result.Optional, err = booleanLiteral(text)
		if err != nil {
			return result, f.problem(field.Pos(), invalidOptionalAttributeMessage)
		}
	}

	// 2. Retain the declared type provenance before reducing it to a literal kind.
	if err := f.compiler.recordAttributeType(fieldType); err != nil {
		return result, err
	}
	result.Type, err = attributeType(fieldType)
	if err != nil {
		return result, f.problem(field.Pos(), err.Error())
	}
	// 3. Validate defaults in declaration scope, then canonicalize type references
	// so consumers in another file do not inherit this file's alias spelling.
	if text, ok := values[meta.DefaultAttribute]; ok {
		value, err := literal(text, result.Type, fieldType, sizes)
		if err != nil {
			return result, f.problem(field.Pos(), invalidDefaultMessage+err.Error())
		}
		value, err = f.validateReference(value)
		if err != nil {
			return result, f.problem(field.Pos(), invalidDefaultMessage+err.Error())
		}
		value, err = f.canonicalDefault(value)
		if err != nil {
			return result, f.problem(field.Pos(), invalidDefaultMessage+err.Error())
		}
		result.Default = &value
	}
	return result, nil
}

func attributeType(typ types.Type) (core.AttributeType, error) {
	result := core.AttributeType{}
	typ = types.Unalias(typ)
	if named, ok := typ.(*types.Named); ok {
		object := named.Obj()
		if object.Pkg() != nil {
			result.NamedType = core.Identity{
				PackagePath: object.Pkg().Path(),
				Name:        object.Name(),
			}
			if result.NamedType.PackagePath == corePackage && result.NamedType.Name == core.TypeRefTypeName {
				result.Kind = core.TypeRefKind
				return result, nil
			}
		}
	}
	switch underlying := typ.Underlying().(type) {
	case *types.Basic:
		switch {
		case underlying.Info()&types.IsString != 0:
			result.Kind = core.StringKind
		case underlying.Info()&types.IsBoolean != 0:
			result.Kind = core.BoolKind
		case underlying.Info()&types.IsInteger != 0:
			result.Kind = core.IntegerKind
		case underlying.Info()&types.IsFloat != 0:
			result.Kind = core.FloatKind
		default:
			return result, fmt.Errorf(unsupportedSchemaScalarTypeFormat, typ)
		}
	case *types.Slice:
		element, err := attributeType(underlying.Elem())
		if err != nil {
			return result, err
		}
		if element.Kind == core.ListKind {
			return result, errors.New(nestedAttributeListMessage)
		}
		result.Kind = core.ListKind
		result.Element = &element
	default:
		return result, fmt.Errorf(unsupportedSchemaAttributeTypeFormat, typ)
	}
	return result, nil
}
