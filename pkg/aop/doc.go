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

// Package aop defines the common method interception contract used by statically
// generated proxies. FunctionInterceptor implementations receive one
// FunctionInvocation regardless of the target method's Go signature.
//
// Invocation values preserve their source types behind Value. Generated bridges
// validate and convert values with ordinary Go assignments; they do not inspect
// runtime values with reflection. Implementations own continuation validity,
// admission, scope protection and cleanup. Self-invocation remains an ordinary
// Go call.
package aop
