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
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	core "github.com/longxi-go/gosr/pkg/annotation"
)

const (
	annotationDefinitionNotFoundFormat     = "annotation definition %s.%s not found"
	invalidSchemaTypeMessage               = "annotation schema must be a named non-generic struct"
	annotationSchemaHasNoStructTypeMessage = "annotation schema has no struct type"
)

type sourceSchema struct {
	definition core.Definition
	fields     map[string]types.Type
	fieldNames map[string]string
	typeName   types.Type
	sizes      types.Sizes
	file       *SourceFile
}

func (c *SourceCompiler) schema(identity core.Identity) (*sourceSchema, error) {
	if err := c.ctx.Err(); err != nil {
		return nil, err
	}
	if entry, ok := c.cache.schemas[identity]; ok {
		return c.useSchema(entry), nil
	}
	// Compile in a clean scope so a cache hit replays only this definition's
	// provenance, independently of earlier annotations in its first consumer.
	input := c.Scope()
	schema, err := input.compileSourceSchema(identity)
	if err != nil {
		return nil, err
	}
	entry := cachedSchema{
		schema:       schema,
		dependencies: input.dependencies,
		references:   input.references,
	}
	c.cache.schemas[identity] = entry
	return c.useSchema(entry), nil
}

func (c *SourceCompiler) compileSourceSchema(identity core.Identity) (*sourceSchema, error) {
	pkg, err := c.load(identity.PackagePath)
	if err != nil {
		return nil, err
	}
	for _, file := range pkg.Syntax {
		source, err := c.sourceFile(pkg.Fset, file)
		if err != nil {
			return nil, err
		}
		for _, declaration := range file.Decls {
			gen, ok := declaration.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				ts := spec.(*ast.TypeSpec)
				if ts.Name.Name != identity.Name {
					continue
				}
				schema, err := source.compileSchema(ts, TypeComments(gen, ts), pkg.TypesInfo.Defs[ts.Name], pkg.TypesSizes)
				if err != nil {
					return nil, err
				}
				schema.definition.Identity = identity
				if err := schema.definition.Validate(); err != nil {
					return nil, source.problem(ts.Pos(), err.Error())
				}
				return schema, nil
			}
		}
	}
	return nil, fmt.Errorf(annotationDefinitionNotFoundFormat, identity.PackagePath, identity.Name)
}

func (f *SourceFile) compileSchema(
	spec *ast.TypeSpec,
	group *ast.CommentGroup,
	object types.Object,
	sizes types.Sizes,
) (*sourceSchema, error) {
	// 1. Keep schema shape explicit: aliases, generic declarations and inherited
	// fields cannot supply an independent annotation contract.
	if spec.Assign.IsValid() || spec.TypeParams != nil {
		return nil, f.problem(spec.Pos(), invalidSchemaTypeMessage)
	}
	declaration, ok := spec.Type.(*ast.StructType)
	if !ok {
		return nil, f.problem(spec.Pos(), invalidSchemaTypeMessage)
	}
	meta, err := f.metadata(group)
	if err != nil {
		return nil, err
	}
	result := &sourceSchema{
		definition: core.Definition{
			Position: f.position(spec.Pos()),
		},
		fields:     make(map[string]types.Type),
		fieldNames: make(map[string]string),
		typeName:   object.Type(),
		sizes:      sizes,
		file:       f,
	}
	// 2. Establish declaration metadata before compiling field-level attributes.
	if err := f.applySchemaMetadata(result, meta); err != nil {
		return nil, err
	}
	structure, ok := object.Type().Underlying().(*types.Struct)
	if !ok {
		return nil, f.problem(spec.Pos(), annotationSchemaHasNoStructTypeMessage)
	}
	// 3. Align AST field groups with go/types fields. compileAttribute rejects
	// embeddings and multi-name fields before their names enter the schema maps.
	fieldIndex := 0
	for _, field := range declaration.Fields.List {
		fieldType := structure.Field(fieldIndex).Type()
		fieldIndex += max(1, len(field.Names))
		attribute, err := f.compileAttribute(field, fieldType, sizes)
		if err != nil {
			return nil, err
		}
		result.definition.Attributes = append(result.definition.Attributes, attribute)
		result.fields[attribute.Name] = fieldType
		result.fieldNames[attribute.Name] = field.Names[0].Name
	}
	result.addImplicitValue()
	return result, nil
}
