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

// Package annotation defines portable source metadata independent of a compiler
// or runtime. Canonical package/type identities let tools compare qualified and
// shorthand usages. Applications require a namespace; developer schemas use
// custom with a current-package name or explicit package reference. Namespace
// spellings do not change identity.
//
// Definitions describe schemas; usages preserve supplied state, effective values
// and source positions. A missing value, an explicit zero and a defaulted zero
// remain distinct. Explicit attribute types come from schema Go fields. An
// undeclared value is optional string metadata without a Go struct field.
// The tools module owns source resolution and Go type checking; consumers own
// domain semantics such as construction or property binding. No application code
// is executed by these data contracts, and metadata does not register a runtime
// object. Values are immutable; callers own mutable definition and usage slices.
//
// MetadataContext prepares generated, typed readers for runtime queries. Find
// and FindAll use exact schema types without reflection or calls to Identity.
// Readers must allocate supported mutable attributes per read; arbitrary reader
// closures do not acquire that guarantee through NewRecord alone.
package annotation
