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
	"bytes"
	"net/http"

	"github.com/longxi-go/gosr/pkg/web"
)

// MockResponse captures a response written by code under test.
type MockResponse interface {
	web.Response
	web.Flusher
	BodyBytes() []byte
	FlushCount() int
}

type mockResponse struct {
	header     *headerStore
	statusCode int
	committed  bool
	body       bytes.Buffer
	flushCount int
}

var _ MockResponse = (*mockResponse)(nil)

// NewResponse returns an independent response fixture with status 200.
func NewResponse() MockResponse {
	return &mockResponse{
		header:     newHeaderStore(),
		statusCode: http.StatusOK,
	}
}

func (r *mockResponse) Header() web.Header {
	return headerView{
		store: r.header,
		write: r.ensureUncommitted,
	}
}

func (r *mockResponse) StatusCode() int {
	return r.statusCode
}

func (r *mockResponse) SetStatusCode(code int) error {
	if err := r.ensureUncommitted(); err != nil {
		return err
	}
	if err := web.ValidateFinalStatusCode(code); err != nil {
		return err
	}
	r.statusCode = code
	return nil
}

func (r *mockResponse) Write(body []byte) (int, error) {
	if err := r.Commit(); err != nil {
		return 0, err
	}
	return r.body.Write(body)
}

func (r *mockResponse) Commit() error {
	r.committed = true
	return nil
}

func (r *mockResponse) Committed() bool {
	return r.committed
}

func (r *mockResponse) Flush() error {
	if err := r.Commit(); err != nil {
		return err
	}
	r.flushCount++
	return nil
}

func (r *mockResponse) BodyBytes() []byte {
	return append([]byte(nil), r.body.Bytes()...)
}

func (r *mockResponse) FlushCount() int {
	return r.flushCount
}

func (r *mockResponse) ensureUncommitted() error {
	if r.committed {
		return web.ErrResponseCommitted
	}
	return nil
}
