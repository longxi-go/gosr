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

// Target describes a semantic declaration site. In particular, an AST field
// representing an interface method is MethodTarget, not FieldTarget. Embedding
// does not inherit an annotation's fields or applications.
type Target string

const (
	StructTarget    Target = "struct"
	InterfaceTarget Target = "interface"
	FunctionTarget  Target = "function"
	MethodTarget    Target = "method"
	FieldTarget     Target = "field"
)

func (t Target) valid() bool {
	switch t {
	case StructTarget, InterfaceTarget, FunctionTarget, MethodTarget, FieldTarget:
		return true
	default:
		return false
	}
}
