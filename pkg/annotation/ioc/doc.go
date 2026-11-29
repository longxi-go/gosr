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

// Package ioc defines portable source schemas for Bean construction, selection,
// activation and event subscription. Definitions contain source intent only:
// they do not discover objects, resolve dependencies, instantiate Beans or wire
// runtime listeners. A consumer translates validated canonical usages into its
// own construction and lifecycle model while implementing these semantics.
//
// Bean requests constructor registration; Component requests allocation and field
// injection. Supplements require a registered Bean, except Order on a Listen
// method. Conditions observe startup definitions and Environment state. Selection,
// ownership, dependency cardinality and lifecycle remain the contracts in pkg/ioc.
// Source tools retain omission separately from zero schema field values; consumers
// must read usage presence when omitted names or property expectations matter.
// Portable HTTP schemas live in the sibling http package. Concrete runtime and
// provider options remain with their owning implementations.
package ioc

const (
	// Namespace groups portable IoC builtins; frameworks may add other definitions.
	Namespace = "ioc"
	// PackagePath owns canonical portable IoC annotation identities.
	PackagePath = "github.com/longxi-go/gosr/pkg/annotation/ioc"
)
