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

const (
	noMetadataAttributesSuffix = " accepts only implicit value metadata"
)

const (
	duplicateMetaAnnotationMessage = "duplicate meta annotation "
	metaMessage                    = "meta "
	targetRequiresValueMessage     = "Target requires value"
	invalidTargetListMessage       = "Target requires a one-dimensional list"
	invalidMetaAnnotationPrefix    = "misplaced or unknown meta annotation "
	missingDefinitionMessage       = "type is not an annotation Definition"
	missingTargetMessage           = "annotation Definition requires Target"
)

type metadata struct {
	name      string
	arguments map[string]string
	pos       token.Pos
}

func (f *SourceFile) metadata(group *ast.CommentGroup) ([]metadata, error) {
	var result []metadata
	if group == nil {
		return result, nil
	}
	for _, comment := range group.List {
		raw := commentLine(comment)
		if len(raw) < len(core.UsagePrefix) || raw[:len(core.UsagePrefix)] != core.UsagePrefix {
			continue
		}
		reference, arguments, err := splitApplication(raw)
		if err != nil {
			return nil, f.problem(comment.Pos(), err.Error())
		}
		identity, err := f.identity(reference)
		if err != nil {
			return nil, f.problem(comment.Pos(), err.Error())
		}
		if identity.PackagePath != metaPackage {
			continue
		}
		values, err := parseArguments(arguments, true)
		if err != nil {
			return nil, f.problem(comment.Pos(), err.Error())
		}
		// Bootstrap metadata uses value only for Target. Other metadata types
		// accept the same implicit string property as ordinary schemas, but it
		// cannot alter definition, repeatability or field declaration semantics.
		if identity.Name != meta.TargetName {
			if text, supplied := values[core.ValueAttribute]; supplied {
				if _, err := stringLiteral(text, false); err != nil {
					return nil, f.problem(comment.Pos(), err.Error())
				}
				delete(values, core.ValueAttribute)
			}
		}
		result = append(result, metadata{
			name:      identity.Name,
			arguments: values,
			pos:       comment.Pos(),
		})
	}
	return result, nil
}

func (f *SourceFile) applySchemaMetadata(schema *sourceSchema, metadata []metadata) error {
	seen := make(map[string]bool)
	for _, item := range metadata {
		if seen[item.name] {
			return f.problem(item.pos, duplicateMetaAnnotationMessage+item.name)
		}
		seen[item.name] = true
		switch item.name {
		case meta.DefinitionName, meta.RepeatableName:
			if len(item.arguments) > 0 {
				return f.problem(item.pos, metaMessage+item.name+noMetadataAttributesSuffix)
			}
			if item.name == meta.RepeatableName {
				schema.definition.Repeatable = true
			}
		case meta.TargetName:
			if len(item.arguments) != 1 {
				return f.problem(item.pos, targetRequiresValueMessage)
			}
			text, ok := item.arguments[core.ValueAttribute]
			if !ok {
				return f.problem(item.pos, targetRequiresValueMessage)
			}
			values, err := listValues(text)
			if err != nil {
				return f.problem(item.pos, invalidTargetListMessage)
			}

			for _, value := range values {
				target, err := stringLiteral(value, false)
				if err != nil {
					return f.problem(item.pos, err.Error())
				}
				schema.definition.Targets = append(schema.definition.Targets, core.Target(target))
			}
		default:
			return f.problem(item.pos, invalidMetaAnnotationPrefix+item.name)
		}
	}
	if !seen[meta.DefinitionName] {
		return f.problem(schema.file.ast.Pos(), missingDefinitionMessage)
	}
	if !seen[meta.TargetName] {
		return f.problem(schema.file.ast.Pos(), missingTargetMessage)
	}
	return nil
}
