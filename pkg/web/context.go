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
	"context"
	"errors"
	"sync/atomic"

	"github.com/longxi-go/gosr/pkg/option"
)

const invalidBindingMessage = "HTTP binding requires a context and exchange"

type bindingKey struct{}

type binding struct {
	exchange Exchange
	closed   atomic.Bool
}

// ReleaseFunc revokes one explicit request binding; repeated release is harmless.
type ReleaseFunc = func()

// Bind returns a request-local Context and revocation callback. The caller must
// release it after all synchronous handlers and their unwind callbacks finish.
// No mock or ambient HTTP object is installed for non-HTTP invocations.
// ctx must be non-nil and carries the caller's cancellation and values. exchange
// must be non-nil and remains transport-owned; binding does not extend its lifetime.
func Bind(ctx context.Context, exchange Exchange) (context.Context, ReleaseFunc, error) {
	if ctx == nil || exchange == nil {
		return nil, nil, errors.New(invalidBindingMessage)
	}
	value := &binding{
		exchange: exchange,
	}
	return context.WithValue(ctx, bindingKey{}, value), func() {
		// Derived Contexts share this revocation state. Keeping a Context
		// after the request must not keep Lookup authorized indefinitely.
		value.closed.Store(true)
	}, nil
}

// Lookup distinguishes an active request binding from an absent or ended one.
// Extracted native objects remain subject to the transport's lifetime rules.
// ctx may be nil; absent or revoked bindings return option.None.
func Lookup(ctx context.Context) option.Option[Exchange] {
	if ctx == nil {
		return option.None[Exchange]()
	}
	value, ok := ctx.Value(bindingKey{}).(*binding)
	if !ok || value.closed.Load() {
		return option.None[Exchange]()
	}
	return option.Some(value.exchange)
}
