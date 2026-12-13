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
	"fmt"
	"io"
	"net"
	"net/http"
	"net/textproto"
	"net/url"
	"slices"
	"strings"

	"github.com/longxi-go/gosr/pkg/web"
)

// MockRequest is a request fixture with setup methods for test input. Its
// production Request.Header remains read-only after setup.
type MockRequest interface {
	web.Request
	SetHeader(name, value string) error
	AddHeader(name, value string) error
}

type mockRequest struct {
	method string
	url    url.URL
	header *headerStore
	body   io.Reader
}

var _ MockRequest = (*mockRequest)(nil)

// NewRequest creates a request fixture from a method, request target and body.
// The body reader is shared across calls and advances as it is read.
func NewRequest(method, target string, body io.Reader) (MockRequest, error) {
	if method == "" {
		return nil, fmt.Errorf("%w: method is required", web.ErrInvalidRequest)
	}
	request, err := http.NewRequest(method, target, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", web.ErrInvalidRequest, err)
	}
	if body == nil {
		body = strings.NewReader("")
	}
	return &mockRequest{
		method: request.Method,
		url:    *request.URL,
		header: newHeaderStore(),
		body:   body,
	}, nil
}

func (r *mockRequest) Method() string {
	return r.method
}

func (r *mockRequest) URL() url.URL {
	return r.url
}

func (r *mockRequest) Header() web.Header {
	return headerView{
		store: r.header,
		write: func() error {
			return web.ErrReadOnlyHeader
		},
	}
}

func (r *mockRequest) Body() io.Reader {
	return r.body
}

func (r *mockRequest) RemoteAddr() net.Addr {
	return nil
}

func (r *mockRequest) SetHeader(name, value string) error {
	return r.header.set(name, value)
}

func (r *mockRequest) AddHeader(name, value string) error {
	return r.header.add(name, value)
}

type headerStore struct {
	values http.Header
}

func newHeaderStore() *headerStore {
	return &headerStore{
		values: make(http.Header),
	}
}

func (s *headerStore) get(name string) string {
	return s.values.Get(name)
}

func (s *headerStore) valuesFor(name string) []string {
	return append([]string(nil), s.values.Values(name)...)
}

func (s *headerStore) names() []string {
	names := make([]string, 0, len(s.values))
	for name := range s.values {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func (s *headerStore) set(name, value string) error {
	canonical, err := canonicalHeaderName(name)
	if err != nil {
		return err
	}
	if err := web.ValidateHeaderValue(value); err != nil {
		return err
	}
	s.values.Set(canonical, value)
	return nil
}

func (s *headerStore) add(name, value string) error {
	canonical, err := canonicalHeaderName(name)
	if err != nil {
		return err
	}
	if err := web.ValidateHeaderValue(value); err != nil {
		return err
	}
	s.values.Add(canonical, value)
	return nil
}

func (s *headerStore) delete(name string) error {
	canonical, err := canonicalHeaderName(name)
	if err != nil {
		return err
	}
	s.values.Del(canonical)
	return nil
}

func canonicalHeaderName(name string) (string, error) {
	if err := web.ValidateHeaderName(name); err != nil {
		return "", err
	}
	return textproto.CanonicalMIMEHeaderKey(name), nil
}
