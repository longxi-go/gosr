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

package webtest

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
)

// MockRequest uses the standard HTTP test request without a second request model.
type MockRequest = http.Request

// MockResponse preserves standard recorder inspection and streaming semantics.
type MockResponse = httptest.ResponseRecorder

// NewRequest creates a request for an explicitly bound in-memory exchange.
// ctx must be non-nil; method, target and body follow httptest.NewRequestWithContext,
// including its defaults and panic behavior. No web.Bind occurs implicitly.
func NewRequest(ctx context.Context, method, target string, body io.Reader) *MockRequest {
	return httptest.NewRequestWithContext(ctx, method, target, body)
}

// NewResponse returns an independent response recorder; it never becomes an
// implicit fallback for a missing live response writer.
func NewResponse() *MockResponse {
	return httptest.NewRecorder()
}
