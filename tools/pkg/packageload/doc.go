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

// Package packageload adapts x/tools package loading with copied configuration
// inputs and deterministic structured diagnostics. Generators retain discovery
// modes, root selection, module isolation, environment and vendor/download
// policies. MetadataMode supports discovery without type checking; RootSyntaxMode
// requests syntax and types for selected roots without requesting all dependency
// syntax. On Unix, readable single-link files with canonical absolute paths may
// use a temporary native Go overlay. Aliased paths and other unsupported selections
// retain go/packages overlay behavior. This package lives in a separate module
// to keep gosr contracts independent of tool dependencies.
package packageload
