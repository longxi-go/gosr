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

import contracts "github.com/longxi-go/gosr/pkg/ioc"

// ScopeName owns the canonical source schema name.
const ScopeName = "Scope"

// LazyName owns the canonical source schema name.
const LazyName = "Lazy"

// DependsOnName owns the canonical source schema name.
const DependsOnName = "DependsOn"

// Scope chooses object ownership for a registered Bean. Without this annotation
// ownership is singleton; an applied Scope requires an explicit nonblank value.
// Built-in identities are singleton, prototype and request. A custom identity
// requires a consumer-provided runtime ownership policy rather than new core code.
//
// +at:annotation:meta.Definition
// +at:annotation:meta.Target={function,struct}
type Scope struct {
	// +at:annotation:meta.Attribute:name=value
	Value contracts.ScopeID
}

// Lazy defers singleton creation until lookup without changing its scope. A
// consumer rejects incompatible Start or lifecycle/event-wide listener contracts.
// Without this flag a singleton is eager. Its implicit string value is metadata
// only and does not control lazy initialization.
//
// +at:annotation:meta.Definition
// +at:annotation:meta.Target={function,struct}
type Lazy struct{}

// DependsOn names a construction and Init prerequisite by active Bean name or
// alias. It is not an injection port or a Start/readiness dependency. Unresolved
// targets, cycles and unsupported ownership relations fail; cleanup reverses the
// same-owner prerequisite relation. Repetition adds distinct named prerequisites.
//
// +at:annotation:meta.Definition
// +at:annotation:meta.Target={function,struct}
// +at:annotation:meta.Repeatable
type DependsOn struct {
	// +at:annotation:meta.Attribute:name=value
	Value string
}
