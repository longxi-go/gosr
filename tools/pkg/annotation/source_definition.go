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

	core "github.com/longxi-go/gosr/pkg/annotation"
	"github.com/longxi-go/gosr/pkg/annotation/meta"
)

// Definitions finds explicit schema declarations without requiring generated
// methods to exist. It resolves metadata identities in this file's alias scope;
// Definition subsequently performs full Schema and field type validation.
func (f *SourceFile) Definitions(packagePath string) ([]core.Identity, error) {
	var identities []core.Identity
	for _, declaration := range f.ast.Decls {
		group, ok := declaration.(*ast.GenDecl)
		if !ok || group.Tok != token.TYPE {
			continue
		}
		for _, spec := range group.Specs {
			typ := spec.(*ast.TypeSpec)
			metadata, err := f.metadata(TypeComments(group, typ))
			if err != nil {
				return nil, err
			}
			for _, item := range metadata {
				if item.name == meta.DefinitionName {
					identities = append(identities, core.Identity{
						PackagePath: packagePath,
						Name:        typ.Name.Name,
					})
					break
				}
			}
		}
	}
	return identities, nil
}

// Definition checks a source-only schema without requiring runtime methods.
// The returned definition owns its mutable attribute and target slices.
func (c *SourceCompiler) Definition(identity core.Identity) (core.Definition, error) {
	schema, err := c.schema(identity)
	if err != nil {
		return core.Definition{}, err
	}
	definition := schema.definition
	definition.Targets = append([]core.Target(nil), definition.Targets...)
	definition.Attributes = append([]core.Attribute(nil), definition.Attributes...)
	for index := range definition.Attributes {
		attribute := &definition.Attributes[index]
		if attribute.Default != nil {
			value := *attribute.Default
			attribute.Default = &value
		}
		if attribute.Type.Element != nil {
			element := *attribute.Type.Element
			attribute.Type.Element = &element
		}
	}
	return definition, nil
}

// ValidateRuntime verifies a schema's exact value-receiver identity method.
// It never invokes the method or application initialization.
func (c *SourceCompiler) ValidateRuntime(identity core.Identity) error {
	schema, err := c.schema(identity)
	if err != nil {
		return err
	}
	_, err = annotationIdentityType(schema)
	return err
}
