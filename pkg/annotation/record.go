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

import "slices"

// Record binds one validated occurrence to a generated concrete value reader.
// Its fields are private to preserve metadata ownership after preparation.
type Record struct {
	usage   Usage
	value   any
	pointer any
	valid   bool
}

// NewRecord accepts a reader verified by source generation. T must be the
// concrete schema struct, its Identity must agree with usage, and read must
// allocate mutable attributes per call. These are generator preconditions:
// arbitrary application closures are not validated or made safe by this factory.
// usage supplies canonical identity, effective attributes and provenance. read
// must be non-nil and return a fresh value on each query; it is not called here.
func NewRecord[T Annotation](usage Usage, read ValueFunc[T]) Record {
	return Record{
		usage: cloneUsage(usage),
		value: valueReader[T]{
			read: read,
		},
		pointer: pointerReader[T]{
			read: read,
		},
		valid: read != nil,
	}
}

type typedReader[T any] interface {
	Read() T
}

type valueReader[T Annotation] struct {
	read ValueFunc[T]
}

func (r valueReader[T]) Read() T {
	return r.read()
}

type pointerReader[T Annotation] struct {
	read ValueFunc[T]
}

func (r pointerReader[T]) Read() *T {
	value := r.read()
	return &value
}

func readerFor[T Annotation](record Record) (typedReader[T], bool) {
	if reader, ok := record.value.(typedReader[T]); ok {
		return reader, true
	}
	reader, ok := record.pointer.(typedReader[T])
	return reader, ok
}

func cloneUsage(usage Usage) Usage {
	usage.Sources = slices.Clone(usage.Sources)
	usage.Attributes = slices.Clone(usage.Attributes)
	return usage
}
