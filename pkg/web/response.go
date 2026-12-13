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

import "net/http"

const maxFinalStatusCode = 599

// ValidateFinalStatusCode reports whether code can represent a final HTTP
// response. Informational responses are transport control, not final output.
func ValidateFinalStatusCode(code int) error {
	if code < http.StatusOK || code > maxFinalStatusCode {
		return ErrInvalidStatusCode
	}
	return nil
}

// Response describes a live server response. Status and Header changes remain
// provisional until Commit or the first body write. The HTTP server owns the
// connection and its lifetime.
type Response interface {
	// Header returns the response Header view. It becomes read-only after commit.
	Header() Header

	// StatusCode returns the currently selected final status code. New responses
	// start at 200 OK.
	StatusCode() int

	// SetStatusCode stages a final status code before commitment. Informational
	// 1xx responses belong to transport control and are outside this contract.
	SetStatusCode(code int) error

	// Write commits status and headers when needed, then writes body bytes.
	Write(body []byte) (int, error)

	// Commit sends the selected status and headers without requiring a body.
	// Repeated calls are harmless.
	Commit() error

	// Committed reports whether the final status and headers have been sent.
	Committed() bool
}

// Flusher is an optional response capability for streaming transports.
type Flusher interface {
	// Flush commits pending headers and makes buffered response bytes visible.
	Flush() error
}
