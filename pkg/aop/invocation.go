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

// InvocationResult contains declared non-error result slots and the method's
// required trailing error. An error with no Values is a short circuit whose
// generated bridge supplies typed zero values; a populated Values slice must
// match the method's complete non-error result tuple.
type InvocationResult struct {
	Values []Value
	Err    error
}

// FunctionInvocation is the call-local frame shared by every interceptor node.
// Implementations own continuation validity, admission and target invocation.
type FunctionInvocation interface {
	JoinPoint
	Context() context.Context
	ReportDiagnostic(Diagnostic)
	// Proceed advances the invocation once with the current argument values.
	// Protocol misuse is returned in InvocationResult.Err as an aop: error.
	Proceed() InvocationResult
	// ProceedWith advances once using the supplied Context and argument values.
	// Protocol misuse is returned in InvocationResult.Err as an aop: error.
	ProceedWith(context.Context, []Argument) InvocationResult
}

// FunctionInterceptor controls whether the invocation continues. Ordinary advice
// adapters may call Proceed automatically according to their advice semantics.
type FunctionInterceptor interface {
	Invoke(FunctionInvocation) InvocationResult
}

// FunctionInterceptorFunc adapts a function to the common interceptor contract.
type FunctionInterceptorFunc func(FunctionInvocation) InvocationResult

// Invoke delegates to the adapted function.
func (f FunctionInterceptorFunc) Invoke(invocation FunctionInvocation) InvocationResult {
	return f(invocation)
}

// ReplayFunctionInvocation exposes explicit downstream replay as an optional
// capability on the same call frame. It does not replace the single-use Proceed.
type ReplayFunctionInvocation interface {
	FunctionInvocation
	// Replay executes another downstream attempt under the invocation's replay rules.
	// Invalid use is returned in InvocationResult.Err as an aop: error.
	Replay(context.Context, []Argument) InvocationResult
}
