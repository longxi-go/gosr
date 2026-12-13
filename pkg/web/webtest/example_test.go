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
	"fmt"
	"net/http"

	"github.com/longxi-go/gosr/pkg/web"
	"github.com/longxi-go/gosr/pkg/web/webtest"
)

func ExampleNewResponse() {
	request, err := webtest.NewRequest(http.MethodGet, "/", nil)
	if err != nil {
		panic(err)
	}
	response := webtest.NewResponse()
	exchange, err := web.NewExchange(request, response)
	if err != nil {
		panic(err)
	}
	if err := exchange.Response().SetStatusCode(http.StatusUnauthorized); err != nil {
		panic(err)
	}
	if _, err := exchange.Response().Write([]byte("denied")); err != nil {
		panic(err)
	}
	fmt.Println(response.StatusCode(), response.Committed(), string(response.BodyBytes()))
	// Output: 401 true denied
}
