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

package annotation

const (
	// UsagePrefix separates annotation applications from unrelated Go comments.
	UsagePrefix = "+at:"
	// ImportPrefix introduces a file-local annotation package binding. It does
	// not replace ordinary Go imports used by compiled field types.
	ImportPrefix = "+annotation:import"
)

// StaticLiteral is source syntax for a meta Attribute default. Unlike a string
// attribute, its literal kind is determined by the schema field it describes.
// Tools validate the complete literal without evaluating functions or resolving
// environment placeholders. An empty string default is written as quoted source.
type StaticLiteral string
