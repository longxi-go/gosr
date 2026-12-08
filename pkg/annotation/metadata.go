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

// MetadataContext owns a stable sequence of validated occurrences. Queries may
// run concurrently when their generated readers obey ValueFunc's isolation
// contract. The zero value represents an empty context.
type MetadataContext struct {
	records []Record
}

// NewMetadata prepares records atomically. It validates record construction and
// portable identities; complete Schema and attribute validation belongs to the
// source compiler. No reader or Identity method executes during preparation.
// records must come from NewRecord with source-validated readers. Their order
// becomes query occurrence order; zero records creates an empty context.
func NewMetadata(records ...Record) (MetadataContext, error) {
	// 1. Reject the entire sequence before publishing a partially valid context.
	for _, record := range records {
		cause := record.usage.Definition.Validate()
		if !record.valid || cause != nil {
			return MetadataContext{}, &Error{
				Code:       InvalidRecord,
				Definition: record.usage.Definition,
				Cause:      cause,
			}
		}
	}
	// 2. Snapshot declaration order independently of later caller edits.
	// Concrete annotation values remain deferred until a query reads them.
	return MetadataContext{
		records: slices.Clone(records),
	}, nil
}

// Has compares canonical identities without constructing annotation values.
func (m MetadataContext) Has(identity Identity) bool {
	for _, record := range m.records {
		if record.usage.Definition == identity {
			return true
		}
	}
	return false
}

// Usages returns independent metadata slices in effective occurrence order.
// Value's immutable representation retains attribute provenance without copying
// or executing application objects.
func (m MetadataContext) Usages() []Usage {
	usages := make([]Usage, len(m.records))
	for index, record := range m.records {
		usages[index] = cloneUsage(record.usage)
	}
	return usages
}
