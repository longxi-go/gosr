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

// Package annotation compiles source-declared annotation schemas and validates
// their applications independently of domain generators and application boot.
// Go structs and explicit metadata define schemas; canonical package identities
// prevent aliases, namespace shorthand and full paths bypassing duplicate rules.
// Source usages retain typed literals, presence, origin and semantic targets.
//
// A SourceCompiler belongs to one sequential generator invocation. File contexts
// keep annotation imports file-local. Scope creates per-package input inventories
// sharing that invocation's checked package and Schema cache. SourceOptions.Packages
// may supply an already checked graph from the exact same build selection; neither
// cache population nor an ordinary Go import alone retains annotation dependencies.
// Cached Schemas replay their own consulted inputs into every consuming scope.
// Builtin catalogs bind namespace/name pairs and explicit spelling aliases to canonical identities;
// explicit references never fall back to scanning other packages. Schema loading
// uses the caller's module/workspace/vendor/overlay selection without executing
// application initialization or rewriting module metadata and dependency source.
// Standard Go loading may populate download and build caches. Schema imports,
// type declarations and constants must check successfully; unrelated application
// function bodies and variable declarations defer to the consumer's final Go
// checker so generated methods can satisfy interfaces on first generation.
//
// Type references receive semantic Go checking during parsing. ResolveType
// independently checks expressions in a detached scope that reuses the
// caller's original named types, preserving assignability and interface checks.
// Supplied type expressions retain source spelling. Default references use
// canonical package paths, including inside composite expressions, to preserve
// declaration scope across files; ResolveType understands this representation.
// Quoted tags, literals and constant expressions retain their Go semantics.
//
// Dependencies and tagged dependency source are returned to the owning generator
// for fingerprinting and persistence; this package never writes generated files.
package annotation
