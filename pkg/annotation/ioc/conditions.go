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

// ConditionalOnBeanName owns the canonical source schema name.
const ConditionalOnBeanName = "ConditionalOnBean"

// ConditionalOnMissingBeanName owns the canonical source schema name.
const ConditionalOnMissingBeanName = "ConditionalOnMissingBean"

// ConditionalOnPropertyName owns the canonical source schema name.
const ConditionalOnPropertyName = "ConditionalOnProperty"

// ProfileName owns the canonical source schema name.
const ProfileName = "Profile"

// ConditionalOnBean requires every supplied type and name predicate to exist
// among accepted Bean definitions. They are independent predicates, not one
// combined candidate selector. If neither is supplied, the declared result type
// is inferred. Repeated applications add requirements; explicit blanks fail.
//
// +at:annotation:meta.Definition
// +at:annotation:meta.Target={function,struct}
// +at:annotation:meta.Repeatable
type ConditionalOnBean struct {
	// +at:annotation:meta.Attribute:name=type,optional=true
	Type annotation.TypeRef

	// +at:annotation:meta.Attribute:name=name,optional=true
	Name string
}

// ConditionalOnMissingBean requires every supplied type and name predicate to be
// absent among accepted definitions. Each predicate is checked independently;
// omission of both infers the declared result type. Repetition adds requirements.
//
// +at:annotation:meta.Definition
// +at:annotation:meta.Target={function,struct}
// +at:annotation:meta.Repeatable
type ConditionalOnMissingBean struct {
	// +at:annotation:meta.Attribute:name=type,optional=true
	Type annotation.TypeRef

	// +at:annotation:meta.Attribute:name=name,optional=true
	Name string
}

// ConditionalOnProperty evaluates startup Environment properties. Required names
// are joined to the optional prefix and combined with AND. HavingValue omission
// uses the consumer's presence/non-false predicate, while an explicit empty value
// requires the exact empty scalar. MatchIfMissing controls missing keys only.
// Repetition adds conjunctive conditions; names cannot be empty or malformed.
//
// +at:annotation:meta.Definition
// +at:annotation:meta.Target={function,struct}
// +at:annotation:meta.Repeatable
type ConditionalOnProperty struct {
	// +at:annotation:meta.Attribute:name=prefix,optional=true
	Prefix string

	// +at:annotation:meta.Attribute:name=name
	Name []string

	// +at:annotation:meta.Attribute:name=havingValue,optional=true
	HavingValue string

	// +at:annotation:meta.Attribute:name=matchIfMissing,default=false
	MatchIfMissing bool
}

// Profile accepts validated Gosr profile predicates combined with OR. An applied
// Profile requires at least one predicate; omission applies no profile filter.
// Predicate syntax and startup Environment evaluation belong to pkg/environment.
//
// +at:annotation:meta.Definition
// +at:annotation:meta.Target={function,struct}
type Profile struct {
	// +at:annotation:meta.Attribute:name=value
	Value []string
}
