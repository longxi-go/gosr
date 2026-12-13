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

package web

import "fmt"

// Header provides case-insensitive access to the HTTP field values owned by a
// request or response. Request headers reject writes; response headers accept
// them until the response commits. Values returns a copy to prevent callers
// from mutating storage outside the owning HTTP object.
type Header interface {
	// Get returns the first value or an empty string when the field is absent.
	Get(name string) string

	// Values returns all values in transport order as an independent slice.
	Values(name string) []string

	// Names returns the unique field names in deterministic order.
	Names() []string

	// Set replaces all values for name with value. Invalid field names and values
	// return ErrInvalidHeaderName or ErrInvalidHeaderValue.
	Set(name, value string) error

	// Add appends value while preserving existing values. Invalid field names and
	// values return ErrInvalidHeaderName or ErrInvalidHeaderValue.
	Add(name, value string) error

	// Delete removes all values for name.
	Delete(name string) error
}

// ValidateHeaderName reports whether name is a valid HTTP field name. Adapters
// use it to keep validation consistent before mutating transport-owned headers.
func ValidateHeaderName(name string) error {
	if name == "" {
		return ErrInvalidHeaderName
	}
	for i := 0; i < len(name); i++ {
		if !isHeaderFieldNameToken(name[i]) {
			return fmt.Errorf("%w: %q", ErrInvalidHeaderName, name)
		}
	}
	return nil
}

// ValidateHeaderValue rejects line breaks and control characters that cannot
// appear in an HTTP field value.
func ValidateHeaderValue(value string) error {
	for i := 0; i < len(value); i++ {
		if !isHeaderFieldValueByte(value[i]) {
			return fmt.Errorf("%w: control character", ErrInvalidHeaderValue)
		}
	}
	return nil
}

func isHeaderFieldValueByte(value byte) bool {
	// HTTP field values allow horizontal tab, visible ASCII and obs-text bytes.
	return value == '\t' || value >= 0x20 && value != 0x7f
}

func isHeaderFieldNameToken(value byte) bool {
	if isASCIIAlphaNumeric(value) {
		return true
	}
	// These punctuation bytes are the RFC token punctuation set. Whitespace,
	// separators, controls and non-ASCII bytes therefore fail closed.
	return value == '!' || value == '#' || value == '$' || value == '%' || value == '&' ||
		value == '\'' || value == '*' || value == '+' || value == '-' || value == '.' ||
		value == '^' || value == '_' || value == '`' || value == '|' || value == '~'
}

func isASCIIAlphaNumeric(value byte) bool {
	return value >= '0' && value <= '9' || value >= 'A' && value <= 'Z' || value >= 'a' && value <= 'z'
}
