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
	"go/types"

	core "github.com/longxi-go/gosr/pkg/annotation"
)

// addImplicitValue normalizes the effective schema after explicit declarations.
// Explicit value fields keep their type and constraints. The implicit property's
// type enters literal validation, but not fieldNames: it has no Go storage slot.
func (schema *sourceSchema) addImplicitValue() {
	if _, explicit := schema.fields[core.ValueAttribute]; explicit {
		return
	}
	schema.definition.Attributes = append(schema.definition.Attributes, core.Attribute{
		Name: core.ValueAttribute,
		Type: core.AttributeType{
			Kind: core.StringKind,
		},
		Optional: true,
	})
	schema.fields[core.ValueAttribute] = types.Typ[types.String]
}
