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

// Package aop defines statically generated interception contracts. Advice reads
// immutable source metadata and call-local argument snapshots; typed Advice
// changes arguments and results through a complete Go function signature.
//
// Implementations own continuation validity, admission, scope protection and
// cleanup. Constructing metadata never grants permission to invoke a managed
// target. Business calls require neither reflective invocation nor a mutable
// argument/result table. Self-invocation remains an ordinary Go call.
package aop
