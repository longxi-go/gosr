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

// Builtin gives a framework annotation its namespace-qualified shorthand. The
// definition retains its package/type identity across shorthand, aliases and
// full references. A compiler invocation composes these declarations; they do
// not register runtime objects or make arbitrary dependency packages discoverable.
type Builtin struct {
	Namespace  string
	Definition Identity
	// Aliases adds explicit namespace-local spellings for this definition. They
	// do not create Go type aliases or change its canonical package/type identity.
	Aliases []string
}
