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
	"errors"
	"net/http"
)

const invalidExchangeMessage = "HTTP exchange requires a request and response writer"

// Exchange pairs the native request and effective response writer. It does not
// duplicate routing, serialization, authentication or application scope APIs.
type Exchange interface {
	// Request returns the effective native request; it is not a detached copy.
	Request() *http.Request
	// Response returns the effective writer, including transport wrappers.
	Response() http.ResponseWriter
}

type exchange struct {
	request  *http.Request
	response http.ResponseWriter
}

// NewExchange preserves the effective transport objects, including writer
// wrappers responsible for commitment, streaming and connection takeover.
// request and response must be non-nil. Neither is copied or closed; their
// transport retains ownership and determines when they may be accessed.
func NewExchange(request *http.Request, response http.ResponseWriter) (Exchange, error) {
	if request == nil || response == nil {
		return nil, errors.New(invalidExchangeMessage)
	}
	return exchange{
		request:  request,
		response: response,
	}, nil
}

func (e exchange) Request() *http.Request {
	return e.request
}

func (e exchange) Response() http.ResponseWriter {
	return e.response
}
