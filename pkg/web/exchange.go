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
	"fmt"
)

// Exchange pairs one server Request with the live Response for that dispatch.
// It does not own either object's lifetime or add routing and application state.
type Exchange interface {
	// Request returns the request associated with this dispatch.
	Request() Request

	// Response returns the live response associated with this dispatch.
	Response() Response
}

type exchange struct {
	request  Request
	response Response
}

// NewExchange pairs the exact Request and Response handles. Neither object is
// copied, closed or retained beyond the host dispatch lifetime.
func NewExchange(request Request, response Response) (Exchange, error) {
	if request == nil || response == nil {
		return nil, fmt.Errorf("%w: request and response are required", ErrInvalidExchange)
	}
	return exchange{
		request:  request,
		response: response,
	}, nil
}

func (e exchange) Request() Request {
	return e.request
}

func (e exchange) Response() Response {
	return e.response
}
