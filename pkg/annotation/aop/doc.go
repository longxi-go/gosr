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

// Package aop declares source schemas for static aspect compilation. Aspect
// identifies an infrastructure role; ordinary IoC declarations still control
// construction and scope. Pointcuts select logical methods before code generation.
package aop

const (
	// PackagePath is the canonical identity owner independently of source aliases.
	PackagePath = "github.com/longxi-go/gosr/pkg/annotation/aop"
	// Namespace provides standard shorthand without an annotation import.
	Namespace = "aop"
)
