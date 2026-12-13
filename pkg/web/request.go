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

import (
	"io"
	"net"
	"net/url"
)

// Request describes one incoming server-side HTTP request. Its Header is a
// read-only view; adapters that need to rewrite a request must return a distinct
// request wrapper. The host server owns and closes Body.
type Request interface {
	// Method returns the HTTP method received by the server.
	Method() string

	// URL returns a copy of the request URL.
	URL() url.URL

	// Header returns the request's read-only Header view.
	Header() Header

	// Body returns the request body reader. Repeated calls share the same reader
	// position; the server adapter owns its lifetime and closure.
	Body() io.Reader

	// RemoteAddr returns the network peer when the transport provides it.
	RemoteAddr() net.Addr
}
