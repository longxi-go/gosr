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
package meta

import "github.com/longxi-go/gosr/pkg/annotation"

// AttributeName owns the canonical source schema name.
const AttributeName = "Attribute"

// Attribute makes a field an explicitly named schema property. A field's Go type
// determines literal validation, including named scalars and scalar lists.
// Required presence is the default; optional omission and default replacement
// are separate policies. A default alone permits omission and never overwrites
// explicit false, zero, empty string or empty list input.
//
// +at:annotation:meta.Definition
// +at:annotation:meta.Target={field}
type Attribute struct {
	// Name declares the external key. Naming it value supplies typed Go storage
	// for whole-value shorthand, replacing the implicit metadata-only property.
	// Go field names never imply an external property.
	//
	// +at:annotation:meta.Attribute:name=name
	Name string

	// Optional allows omission while retaining absence when no default exists.
	//
	// +at:annotation:meta.Attribute:name=optional,default=false
	Optional bool

	// Default holds a static literal checked against the described field, not
	// necessarily a string literal. It cannot invoke functions or read properties.
	//
	// +at:annotation:meta.Attribute:name=default,optional=true
	Default annotation.StaticLiteral
}
