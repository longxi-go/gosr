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
	"fmt"
	"net/http"

	"github.com/longxi-go/gosr/pkg/web"
	"github.com/longxi-go/gosr/pkg/web/webtest"
)

func ExampleBind() {
	request, err := webtest.NewRequest(http.MethodGet, "/orders", nil)
	if err != nil {
		panic(err)
	}
	response := webtest.NewResponse()
	exchange, err := web.NewExchange(request, response)
	if err != nil {
		panic(err)
	}
	ctx, release, err := web.Bind(context.Background(), exchange)
	if err != nil {
		panic(err)
	}
	fmt.Println(web.Lookup(ctx).Unwrap().Request().URL().Path)
	// Revocation also affects derived Contexts; saved native objects still obey
	// the transport lifetime and must not be used after request completion.
	release()
	fmt.Println(web.Lookup(ctx).IsSome())
	// Output:
	// /orders
	// false
}
