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
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/longxi-go/gosr/pkg/web"
)

func TestExchangeRequiresExplicitActiveBinding(t *testing.T) {
	ctx := context.Background()
	if web.Lookup(ctx).IsSome() {
		t.Fatal("non-HTTP invocation acquired an implicit exchange")
	}
	request := httptest.NewRequest(http.MethodGet, "/orders", nil)
	response := httptest.NewRecorder()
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
