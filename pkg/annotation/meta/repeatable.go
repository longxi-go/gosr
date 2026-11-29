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

// RepeatableName owns the canonical source schema name.
const RepeatableName = "Repeatable"

// Repeatable permits multiple applications of a schema on one declaration.
// Its absence means nonrepeatable. It does not relax domain rules such as unique
// qualifiers or one constructor selector per named parameter.
//
// +at:annotation:meta.Definition
// +at:annotation:meta.Target={struct}
type Repeatable struct{}
