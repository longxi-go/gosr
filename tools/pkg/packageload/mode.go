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

package packageload

import "golang.org/x/tools/go/packages"

// MetadataMode loads the package identity and source-file inventory needed for
// discovery. It deliberately omits syntax and type checking so a generator
// can inspect an application before generated files exist.
const MetadataMode packages.LoadMode = packages.NeedModule | packages.NeedName |
	packages.NeedFiles | packages.NeedCompiledGoFiles

// RootSyntaxMode loads complete syntax and type information for requested root
// packages. Dependencies are resolved through export data and are loaded with
// the information required by the root checker; callers should add NeedDeps
// only when they explicitly need every dependency source graph.
const RootSyntaxMode packages.LoadMode = MetadataMode | packages.NeedImports |
	packages.NeedTypes | packages.NeedTypesInfo | packages.NeedSyntax |
	packages.NeedTypesSizes
