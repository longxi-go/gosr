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

// Value carries one invocation value without exposing its erased storage.
// A zero Value is invalid; ValueOf creates a valid value even when its payload
// is a typed nil.
type Value struct {
	data  any
	valid bool
}

type typedValue[T any] struct {
	value T
}

// ValueOf retains the source type in a private typed box. Generated bridges use
// that source type to emit ordinary Go assignments without runtime reflection.
func ValueOf[T any](value T) Value {
	return Value{
		data: typedValue[T]{
			value: value,
		},
		valid: true,
	}
}

// ValueAs retrieves a Value only when it was created with the exact requested
// source type. Generated bridges perform any permitted Go assignment after this
// typed extraction, preserving static interface assignment rules.
func ValueAs[T any](value Value) (T, error) {
	boxed, ok := value.data.(typedValue[T])
	if !value.valid || !ok {
		var zero T

		return zero, &Error{
			Code: InvalidValue,
		}
	}

	return boxed.value, nil
}
