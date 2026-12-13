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

import "errors"

var (
	// ErrInvalidExchange indicates that an Exchange is missing a Request or Response.
	ErrInvalidExchange = errors.New("web: invalid exchange")
	// ErrReadOnlyHeader indicates that a request-owned Header does not accept writes.
	ErrReadOnlyHeader = errors.New("web: request header is read-only")
	// ErrResponseCommitted indicates that committed response metadata cannot change.
	ErrResponseCommitted = errors.New("web: response is committed")
	// ErrInvalidStatusCode indicates that a final HTTP status code is outside 200–599.
	ErrInvalidStatusCode = errors.New("web: invalid final status code")
	// ErrInvalidHeaderName indicates that a Header field name is not an HTTP token.
	ErrInvalidHeaderName = errors.New("web: invalid header name")
	// ErrInvalidHeaderValue indicates that a Header field value contains a forbidden control byte.
	ErrInvalidHeaderValue = errors.New("web: invalid header value")
	// ErrInvalidRequest indicates that a request fixture could not be constructed.
	ErrInvalidRequest = errors.New("web: invalid request")
)
