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

package aop

import "context"

// JoinPoint exposes call-local argument slots and immutable source metadata.
// Reading a slot does not transfer ownership of referenced business objects.
type JoinPoint interface {
	Signature() Signature
	Args() []Argument
}

// ProceedingJoinPoint advances an opaque business tuple through its error channel.
// The method bridge retains the tuple; generic Advice cannot fabricate it.
type ProceedingJoinPoint interface {
	JoinPoint
	Proceed(context.Context) error
}

// TypedJoinPoint preserves the complete callable type selected by source checks.
// F's signature is a compiler responsibility, not a runtime reflection operation.
type TypedJoinPoint[F any] interface {
	JoinPoint
	Next() F
}

// ReplayJoinPoint grants an explicit repeatable downstream capability. Each
// attempt supplies the complete original signature and must finish unwinding
// before another starts. Ordinary TypedJoinPoint.Next remains single-use.
type ReplayJoinPoint[F any] interface {
	JoinPoint
	Replay() F
}

// ProceedFunc is the common control channel, not an erased business signature.
type ProceedFunc = func(context.Context) error

// Argument pairs one declaration slot with a shallow business value. The top-level
// snapshot is isolated; pointers, maps and slices retain normal Go sharing.
type Argument struct {
	Parameter Parameter
	Value     any
}
