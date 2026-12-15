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

package aop_test

import (
	"context"
	"testing"

	"github.com/longxi-go/gosr/pkg/aop"
)

var (
	_ aop.FunctionInterceptor = functionInterceptorFunc(nil)
	_ aop.FunctionInvocation  = (*functionInvocation)(nil)
)

func TestFunctionInterceptorUsesOneInvocationContract(t *testing.T) {
	interceptor := functionInterceptorFunc(func(invocation aop.FunctionInvocation) aop.InvocationResult {
		return invocation.Proceed()
	})

	for _, methodName := range []string{"Find", "Remove"} {
		invocation := &functionInvocation{
			signature: signature(t, methodName),
		}
		result := interceptor.Invoke(invocation)
		if result.Err != nil || invocation.proceeded != 1 {
			t.Fatalf("%s invocation result = %+v, proceeds = %d", methodName, result, invocation.proceeded)
		}
	}
}

func signature(t *testing.T, methodName string) aop.Signature {
	t.Helper()
	signature, err := aop.NewFunctionSignature(aop.FunctionSignatureDefinition{
		Identity: aop.MethodIdentity{
			BeanID: "orders",
			Name:   methodName,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return signature
}

type functionInterceptorFunc func(aop.FunctionInvocation) aop.InvocationResult

func (f functionInterceptorFunc) Invoke(invocation aop.FunctionInvocation) aop.InvocationResult {
	return f(invocation)
}

type functionInvocation struct {
	signature aop.Signature
	proceeded int
	result    aop.InvocationResult
}

func (i *functionInvocation) Signature() aop.Signature {
	return i.signature
}

func (i *functionInvocation) Arguments() []aop.Argument {
	return nil
}

func (i *functionInvocation) Context() context.Context {
	return context.Background()
}

func (*functionInvocation) ReportDiagnostic(aop.Diagnostic) {}

func (i *functionInvocation) Proceed() aop.InvocationResult {
	i.proceeded++
	return i.result
}

func (i *functionInvocation) ProceedWith(context.Context, []aop.Argument) aop.InvocationResult {
	return i.Proceed()
}
