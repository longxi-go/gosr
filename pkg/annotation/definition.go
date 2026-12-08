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

import "go/token"

// AttributeType records the source field's literal form and optional named Go
// identity. Element is present only for one-dimensional lists. A named scalar
// retains its identity while sharing the underlying scalar's literal grammar;
// width and assignability checks belong to a source compiler with Go type data.
type AttributeType struct {
	Kind      ValueKind
	NamedType Identity
	Element   *AttributeType
}

// Attribute describes an explicitly named schema property. Optional permits
// omission without a default; a Default independently permits omission and fills
// only omitted values. Required presence never implies nonempty content.
type Attribute struct {
	Name     string
	Type     AttributeType
	Optional bool
	Default  *Value
	Position token.Position
}

// Required excludes attributes whose default supplies an omitted value. It never
// infers presence from whether an effective value is false, zero or empty.
func (a Attribute) Required() bool {
	return !a.Optional && a.Default == nil
}

// Definition describes a schema, separate from any application of that schema.
// Targets and declared attributes do not inherit through Go embedding. Source
// compilers append optional string metadata named "value" when no explicit value
// attribute exists. That implicit attribute has no default and no Go struct field.
// An explicit value declaration retains its type, presence policy and default.
// Source tools own construction and consumers must not mutate shared definitions.
type Definition struct {
	Identity   Identity
	Targets    []Target
	Attributes []Attribute
	Repeatable bool
	Position   token.Position
}
