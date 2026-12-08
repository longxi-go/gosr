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

import "github.com/longxi-go/gosr/pkg/option"

// Find reads an exact concrete schema value or pointer. No occurrence returns
// None; multiple occurrences panic with AmbiguousQuery before any reader runs.
// Assignability to other interfaces does not create additional query identities.
func Find[T Annotation](metadata MetadataContext) option.Option[T] {
	// 1. Establish a unique exact match before invoking any reader, so an
	// ambiguous query cannot allocate values or trigger reader side effects.
	var selected typedReader[T]
	for _, record := range metadata.records {
		reader, ok := readerFor[T](record)
		if !ok {
			continue
		}
		if selected != nil {
			panic(&Error{
				Code:       AmbiguousQuery,
				Definition: record.usage.Definition,
			})
		}
		selected = reader
	}
	if selected == nil {
		return option.None[T]()
	}
	// 2. Read only after uniqueness is known; the reader owns value isolation.
	return option.Some(selected.Read())
}

// FindAll reads independent values for every exact concrete match, preserving
// effective occurrence order. An absent annotation produces an empty slice.
func FindAll[T Annotation](metadata MetadataContext) []T {
	var values []T
	for _, record := range metadata.records {
		if reader, ok := readerFor[T](record); ok {
			values = append(values, reader.Read())
		}
	}
	return values
}
