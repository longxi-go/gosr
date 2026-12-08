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
	"embed"
	"errors"
	"fmt"
	"go/token"
	"strconv"
	"strings"

	core "github.com/longxi-go/gosr/pkg/annotation"
	"github.com/longxi-go/gosr/pkg/codegen/render"
)

const (
	valueTemplatePath                    = "templates/value.go.tmpl"
	valueTemplateName                    = "value"
	recordTemplateName                   = "record"
	invalidMaterializationOptionsMessage = "materialization requires a package path, reader identifier prefix and import set"
	materializationReaderFormat          = "%s%d"
	usageReaderSuffix                    = "Usage"
	identityTypeName                     = "Identity"
	identityMethodName                   = "Identity"
	missingAnnotationMethodMessage       = "runtime annotation requires a value-receiver Identity() annotation.Identity method in its owner package"
	unknownMaterializedAttributeFormat   = "unknown materialized attribute %s"
)

//go:embed templates/value.go.tmpl
var valueTemplates embed.FS

// Materialize emits concrete struct readers from compiler-validated usages.
// Source-only schemas remain valid without Annotation; runtime materialization
// requires an owner method. Schema lookup may populate this invocation's analysis
// cache and dependency inventory. The caller's import set is extended even if a
// later occurrence fails; no source or output files are written.
func (c *SourceCompiler) Materialize(options MaterializeOptions) (Materialization, error) {
	var result Materialization
	if options.PackagePath == "" || options.Imports == nil ||
		!token.IsIdentifier(options.ReaderPrefix) || options.ReaderPrefix == blankIdentifier {
		return result, errors.New(invalidMaterializationOptionsMessage)
	}
	templates, err := render.ParseFS(valueTemplates, nil, valueTemplatePath)
	if err != nil {
		return result, err
	}
	for index, usage := range options.Usages {
		view, err := c.materializedUsage(options, usage, index)
		if err != nil {
			return Materialization{}, err
		}
		declaration, err := templates.Execute(valueTemplateName, view)
		if err != nil {
			return Materialization{}, err
		}
		record, err := templates.Execute(recordTemplateName, view)
		if err != nil {
			return Materialization{}, err
		}
		result.Declarations = append(result.Declarations, string(declaration))
		result.Records = append(result.Records, strings.TrimSpace(string(record)))
	}
	if _, err := options.Imports.List(); err != nil {
		return Materialization{}, err
	}
	return result, nil
}

func (c *SourceCompiler) materializedUsage(options MaterializeOptions, usage core.Usage, index int) (materializedView, error) {
	// 1. Detach and normalize positions before constructing either reader.
	usage, err := c.portableUsage(usage)
	if err != nil {
		return materializedView{}, err
	}
	schema, err := c.schema(usage.Definition)
	if err != nil {
		return materializedView{}, err
	}
	// 2. Require the runtime value method and a name accessible to the output
	// package; source-only schema validity does not imply materializability.
	identityType, err := annotationIdentityType(schema)
	if err != nil {
		return materializedView{}, fmt.Errorf(annotationFormat, schema.definition.Position, err)
	}
	visible, err := literalType(schema.typeName, options.PackagePath)
	if err != nil {
		return materializedView{}, fmt.Errorf(annotationFormat, schema.definition.Position, err)
	}
	view := materializedView{
		Core:   strings.TrimSuffix(options.Imports.Type(identityType), identityTypeName),
		Reader: fmt.Sprintf(materializationReaderFormat, options.ReaderPrefix, index),
		Type:   options.Imports.Type(visible),
	}
	view.UsageReader = view.Reader + usageReaderSuffix
	view.Definition = identityExpression(view.Core, usage.Definition)
	view.Target = targetExpression(view.Core, usage.Target)
	view.Position = positionExpression(options.Imports, usage.Position)
	for _, position := range usage.Sources {
		view.Sources = append(view.Sources, positionExpression(options.Imports, position))
		view.PositionType = positionType(options.Imports)
	}
	// 3. Concrete readers assign only declared Go fields. Implicit value belongs
	// exclusively to metadata; emitting it would invent a nonexistent struct field.
	// Usage readers retain every attribute and its independent presence/origin.
	for _, attribute := range usage.Attributes {
		fieldType, exists := schema.fields[attribute.Name]
		if !exists {
			return materializedView{}, fmt.Errorf(unknownMaterializedAttributeFormat, attribute.Name)
		}
		fieldName, declared := schema.fieldNames[attribute.Name]
		if declared && attribute.Origin != core.AbsentOrigin {
			literal, err := materializedLiteral(options, fieldType, attribute.Value)
			if err != nil {
				return materializedView{}, fmt.Errorf(annotationFormat, schema.definition.Position, err)
			}
			view.Fields = append(view.Fields, materializedField{
				Name:  fieldName,
				Value: literal,
			})
		}
		view.Attributes = append(view.Attributes, materializedAttribute{
			Name:     strconv.Quote(attribute.Name),
			Value:    view.metadataValue(attribute.Value),
			Present:  attribute.Present,
			Origin:   originExpression(view.Core, attribute.Origin),
			Position: positionExpression(options.Imports, attribute.Position),
		})
	}
	return view, nil
}
