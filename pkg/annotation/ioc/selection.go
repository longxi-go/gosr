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

import "github.com/longxi-go/gosr/pkg/annotation"

// QualifierName owns the canonical source schema name.
const QualifierName = "Qualifier"

// ExposeName owns the canonical source schema name.
const ExposeName = "Expose"

// PrimaryName owns the canonical source schema name.
const PrimaryName = "Primary"

// Qualifier adds one nonblank candidate qualifier. Repetition permits distinct
// qualifiers, not duplicates. Injection selects all supplied qualifiers together.
//
// +at:annotation:meta.Definition
// +at:annotation:meta.Target={function,struct}
// +at:annotation:meta.Repeatable
type Qualifier struct {
	// +at:annotation:meta.Attribute:name=value
	Value string
}

// Expose adds a Go contract type without removing the declared result contract
// (*T for a Component). The result must be assignable to the referenced value
// type; duplicate contracts fail. Type expressions resolve in the declaring
// file's actual Go imports, including aliases, pointers and composite types.
//
// +at:annotation:meta.Definition
// +at:annotation:meta.Target={function,struct}
// +at:annotation:meta.Repeatable
type Expose struct {
	// +at:annotation:meta.Attribute:name=value
	Value annotation.TypeRef
}

// Primary resolves single or optional dependency ambiguity only when exactly one
// matching candidate is primary. Collection selection keeps all matches. Its
// absence means false. Its implicit string value is metadata only and cannot
// disable the flag or choose a candidate.
//
// +at:annotation:meta.Definition
// +at:annotation:meta.Target={function,struct}
type Primary struct{}
