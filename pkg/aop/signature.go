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

import (
	"github.com/longxi-go/gosr/pkg/annotation"
	"github.com/longxi-go/gosr/pkg/option"
)

// Signature describes a logical method independently of its declaration source.
// Implementations expose declaration metadata only; they do not grant target
// access or invocation rights.
type Signature interface {
	Identity() MethodIdentity
	Name() string
	Parameters() []Parameter
	Annotations() annotation.MetadataContext
	HasContext() bool
	HasError() bool
	Interfaces() []TypeDescriptor
	Results() []TypeDescriptor
}

// Lookup queries one typed annotation from a method signature. A nil signature
// has no annotations. This is a package function because Go interfaces cannot
// declare methods with type parameters.
func Lookup[T annotation.Annotation](signature Signature) option.Option[T] {
	if signature == nil {
		return option.None[T]()
	}
	return annotation.Find[T](signature.Annotations())
}

// LookupAll returns effective annotation occurrences in declaration order.
// It returns nil when signature is nil.
func LookupAll[T annotation.Annotation](signature Signature) []T {
	if signature == nil {
		return nil
	}
	return annotation.FindAll[T](signature.Annotations())
}
