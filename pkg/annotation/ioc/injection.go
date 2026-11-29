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

// +annotation:import:alias=meta,path="github.com/longxi-go/gosr/pkg/annotation/meta"
package ioc

// InjectName owns the canonical source schema name.
const InjectName = "Inject"

// ParamName owns the canonical source schema name.
const ParamName = "Param"

// Inject requests assignment of a named component field. Bare use selects by
// field type; name/alias and qualifiers refine that selection conjunctively.
// The consumer rejects embedded and Context fields and preserves its supported
// direct, optional, collection and deferred dependency forms. Without Inject a
// field is untouched. Explicit blank selectors and duplicate qualifiers fail.
//
// +at:annotation:meta.Definition
// +at:annotation:meta.Target={field}
type Inject struct {
	// +at:annotation:meta.Attribute:name=name,optional=true
	Name string

	// +at:annotation:meta.Attribute:name=qualifiers,optional=true
	Qualifiers []string
}

// Param refines selection for one existing named constructor parameter. Metadata
// lives on the constructor because Go parameters have no separate comment target.
// Each parameter may be selected once; name or qualifiers must be supplied, and
// blank, unknown, underscore and Context parameters are invalid targets.
//
// +at:annotation:meta.Definition
// +at:annotation:meta.Target={function}
// +at:annotation:meta.Repeatable
type Param struct {
	// +at:annotation:meta.Attribute:name=parameter
	Parameter string

	// +at:annotation:meta.Attribute:name=name,optional=true
	Name string

	// +at:annotation:meta.Attribute:name=qualifiers,optional=true
	Qualifiers []string
}
