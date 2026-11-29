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

// BeanName owns the canonical source schema name.
const BeanName = "Bean"

// ComponentName owns the canonical source schema name.
const ComponentName = "Component"

// Bean requests registration through a package-level constructor returning T or
// (T, error). The constructor must not be variadic or an open generic. An omitted
// name derives from its declaration; an explicitly blank name is invalid. Aliases
// share the same object and lifecycle identity and must be unique and nonblank.
//
// +at:annotation:meta.Definition
// +at:annotation:meta.Target={function}
type Bean struct {
	// +at:annotation:meta.Attribute:name=name,optional=true
	Name string

	// +at:annotation:meta.Attribute:name=aliases,optional=true
	Aliases []string
}

// Component requests registration by allocating a named, nongeneric struct and
// applying Inject field assignments, without invoking a constructor. Its omitted
// name derives from the type. Explicit names and aliases follow Bean's identity
// rules. Neither schema performs registration just by being compiled as Go.
//
// +at:annotation:meta.Definition
// +at:annotation:meta.Target={struct}
type Component struct {
	// +at:annotation:meta.Attribute:name=name,optional=true
	Name string

	// +at:annotation:meta.Attribute:name=aliases,optional=true
	Aliases []string
}
