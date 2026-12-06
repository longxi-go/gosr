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

package option

// Option carries a value independently of its presence. It does not copy objects
// reachable through pointers, maps or slices.
type Option[T any] struct {
	value   T
	present bool
}

// Some retains value, including a typed nil, as present.
func Some[T any](value T) Option[T] {
	return Option[T]{
		value:   value,
		present: true,
	}
}

// None constructs an absent value, equivalent to the zero Option.
func None[T any]() Option[T] {
	return Option[T]{}
}

// IsSome reports presence independently of the stored value.
func (o Option[T]) IsSome() bool {
	return o.present
}

// Unwrap returns the present value. Absence is a programming error reported with
// AbsentError; callers handling an expected absence must check IsSome first.
func (o Option[T]) Unwrap() T {
	if !o.present {
		panic(AbsentError{})
	}
	return o.value
}
