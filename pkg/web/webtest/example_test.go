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

package webtest_test

import (
	"context"
	"fmt"
	"net/http"

	"github.com/longxi-go/gosr/pkg/web"
	"github.com/longxi-go/gosr/pkg/web/webtest"
)

func ExampleNewResponse() {
	request := webtest.NewRequest(context.Background(), http.MethodGet, "/", nil)
	response := webtest.NewResponse()
	exchange, err := web.NewExchange(request, response)
	if err != nil {
		panic(err)
	}
	exchange.Response().WriteHeader(http.StatusUnauthorized)
	fmt.Println(response.Code)
	// Output: 401
}
