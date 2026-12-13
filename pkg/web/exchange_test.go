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

package web_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/longxi-go/gosr/pkg/web"
	"github.com/longxi-go/gosr/pkg/web/webtest"
)

func TestExchangeRequiresExplicitActiveBinding(t *testing.T) {
	ctx := context.Background()
	if web.Lookup(ctx).IsSome() {
		t.Fatal("non-HTTP invocation acquired an implicit exchange")
	}
	request, err := webtest.NewRequest(http.MethodGet, "/orders", nil)
	if err != nil {
		t.Fatal(err)
	}
	response := webtest.NewResponse()
	exchange, err := web.NewExchange(request, response)
	if err != nil {
		t.Fatal(err)
	}
	bound, release, err := web.Bind(ctx, exchange)
	if err != nil {
		t.Fatal(err)
	}
	if got := web.Lookup(bound).Unwrap(); got.Request() != request || got.Response() != response {
		t.Fatal("request and response identity changed")
	}
	release()
	release()
	if web.Lookup(bound).IsSome() {
		t.Fatal("expired binding remained available")
	}
}

func TestNewExchangeRejectsMissingRequestOrResponse(t *testing.T) {
	response := webtest.NewResponse()
	if _, err := web.NewExchange(nil, response); !errors.Is(err, web.ErrInvalidExchange) {
		t.Fatalf("nil request error = %v", err)
	}
	request, err := webtest.NewRequest(http.MethodGet, "/", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := web.NewExchange(request, nil); !errors.Is(err, web.ErrInvalidExchange) {
		t.Fatalf("nil response error = %v", err)
	}
}
