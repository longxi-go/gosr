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
	"slices"
	"strings"

	core "github.com/longxi-go/gosr/pkg/annotation"
)

const (
	invalidApplicationTargetFormat = "annotation %s is not allowed on target %q"
)

const (
	unsupportedAnnotationSyntaxMessage = "unsupported annotation syntax "
	duplicateAnnotationMessage         = "duplicate annotation "
	missingRequiredAttributeMessage    = "missing required attribute "
	unknownAttributeMessage            = "unknown attribute "
	attributeErrorFormat               = "%s: %s"
)

// Parse validates every visible application, including known foreign domains.
// Consumers interpret only their canonical definition identities after this
// shared validation, rather than configuring parser visibility by processor.
// group is one declaration's comment group; target is supplied by the caller's
// semantic AST traversal. Duplicate checks apply within that group, in source order.
func (f *SourceFile) Parse(group *ast.CommentGroup, target core.Target) ([]core.Usage, error) {
	if err := f.compiler.ctx.Err(); err != nil {
		return nil, err
	}
	var result []core.Usage
	if group == nil {
		return result, nil
	}
	seen := make(map[core.Identity]bool)
	for _, comment := range group.List {
		raw := commentLine(comment)
		for _, prefix := range f.compiler.options.RejectedPrefixes {
			if strings.HasPrefix(raw, prefix) {
				return nil, f.problem(comment.Pos(), unsupportedAnnotationSyntaxMessage+raw)
			}
		}
		if !strings.HasPrefix(raw, core.UsagePrefix) {
			continue
		}
		reference, arguments, err := splitApplication(raw)
		if err != nil {
			return nil, f.problem(comment.Pos(), err.Error())
		}
		// 1. Canonicalize spelling before target and duplicate checks so aliases
		// cannot bypass a schema's placement or repeatability constraints.
		identity, err := f.identity(reference)
		if err != nil {
			return nil, f.problem(comment.Pos(), err.Error())
		}
		schema, err := f.compiler.schema(identity)
		if err != nil {
			return nil, f.problem(comment.Pos(), err.Error())
		}
		if !slices.Contains(schema.definition.Targets, target) {
			return nil, f.problem(comment.Pos(), fmt.Sprintf(invalidApplicationTargetFormat, identity.Name, target))
		}
		if seen[identity] && !schema.definition.Repeatable {
			return nil, f.problem(comment.Pos(), duplicateAnnotationMessage+identity.Name)
		}
		seen[identity] = true
		values, err := parseArguments(arguments, true)
		if err != nil {
			return nil, f.problem(comment.Pos(), err.Error())
		}
		usage := core.Usage{
			Definition: identity,
			Target:     target,
			Position:   f.position(comment.Pos()),
		}
		// 2. Emit values in schema order and preserve supplied/default/absent
		// origins independently of whether the effective value is zero or empty.
		for _, attribute := range schema.definition.Attributes {
			value := core.AttributeValue{
				Name:   attribute.Name,
				Origin: core.AbsentOrigin,
			}
			if text, supplied := values[attribute.Name]; supplied {
				value.Value, err = literal(text, attribute.Type, schema.fields[attribute.Name], schema.sizes)
				if err != nil {
					return nil, f.problem(comment.Pos(), fmt.Sprintf(attributeErrorFormat, attribute.Name, err))
				}
				value.Value, err = f.validateReference(value.Value)
				if err != nil {
					return nil, f.problem(comment.Pos(), fmt.Sprintf(attributeErrorFormat, attribute.Name, err))
				}
				value.Present = true
				value.Origin = core.SuppliedOrigin
				value.Position = usage.Position
				delete(values, attribute.Name)
			} else if attribute.Default != nil {
				value.Value = *attribute.Default
				value.Origin = core.DefaultOrigin
				value.Position = attribute.Position
			} else if attribute.Required() {
				return nil, f.problem(comment.Pos(), missingRequiredAttributeMessage+attribute.Name)
			}
			usage.Attributes = append(usage.Attributes, value)
		}
		// 3. Diagnose leftover attributes deterministically after known fields.
		if len(values) > 0 {
			names := make([]string, 0, len(values))
			for name := range values {
				names = append(names, name)
			}
			slices.Sort(names)
			return nil, f.problem(comment.Pos(), unknownAttributeMessage+names[0])
		}
		result = append(result, usage)
	}
	return result, nil
}
