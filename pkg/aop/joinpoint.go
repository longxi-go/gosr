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

package aop

// JoinPoint exposes call-local argument slots and immutable source metadata.
// The returned slice is detached; referenced business objects retain normal Go
// pointer, map and slice sharing semantics.
type JoinPoint interface {
	Signature() Signature
	Arguments() []Argument
}

// Argument keeps declaration metadata paired with one opaque invocation value.
// Callers can replace the value while the compiler-owned parameter metadata stays
// fixed to its original position and static type.
type Argument struct {
	parameter Parameter
	value     Value
}

// NewArgument pairs one compiler-described parameter with its invocation value.
// The target bridge validates metadata and type compatibility before invocation.
func NewArgument(parameter Parameter, value Value) Argument {
	return Argument{
		parameter: parameter,
		value:     value,
	}
}

// Parameter returns the original declaration slot for this argument.
func (a Argument) Parameter() Parameter {
	return a.parameter
}

// Value returns the opaque value associated with the declaration slot.
func (a Argument) Value() Value {
	return a.value
}

// WithValue returns a copy with a replacement value and unchanged declaration
// metadata. Go pointers, maps and slices inside the value are not deep-copied.
func (a Argument) WithValue(value Value) Argument {
	a.value = value
	return a
}
