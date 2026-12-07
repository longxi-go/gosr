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

import "context"

// ErrorHandler maps a propagated HTTP-entry failure to a response. The adapter
// stops native dispatch before calling it and must not call it after commitment.
// Returned errors are diagnostic failures, not a second response opportunity.
type ErrorHandler interface {
	// HandleError receives the request Context, active Exchange and propagated
	// entry error. It may write one response before commitment. A returned
	// error reports policy failure; it does not request another response write.
	HandleError(context.Context, Exchange, error) error
}

// ErrorHandlerFunc permits a named function to implement a response policy.
type ErrorHandlerFunc func(context.Context, Exchange, error) error

func (f ErrorHandlerFunc) HandleError(ctx context.Context, exchange Exchange, err error) error {
	return f(ctx, exchange, err)
}
