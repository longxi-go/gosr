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
	"go/token"
	"slices"

	"github.com/longxi-go/gosr/pkg/annotation"
	"github.com/longxi-go/gosr/pkg/option"
)

const (
	contextPackage = "context"
	contextType    = "Context"
	errorType      = "error"
)

// FunctionSignature is compiler-produced declaration data. Its sequences are
// detached on construction; it contains neither a callable target nor admission.
type FunctionSignature struct {
	Identity   MethodIdentity
	Parameters []Parameter
	Interfaces []TypeDescriptor
	Results    []TypeDescriptor
	Metadata   annotation.MetadataContext
}

// Signature detaches mutable input while preserving resolved annotation records.
type Signature struct {
	definition FunctionSignature
}

// NewSignature validates portable declaration data and isolates its sequences.
// Schema semantics and Go type compatibility remain static compiler duties.
// definition supplies the Bean/method identity and ordered declaration slots;
// parameter indexes must be contiguous and only the final slot may be variadic.
// Its metadata readers must obey annotation.NewMetadata's ownership contract.
func NewSignature(definition FunctionSignature) (Signature, error) {
	// 1. Reject an incomplete logical method identity before inspecting slots.
	if definition.Identity.BeanID == "" || !token.IsIdentifier(definition.Identity.Name) || definition.Identity.Name == "_" {
		return Signature{}, &Error{
			Code: InvalidSignature,
		}
	}
	// 2. Preserve positional correspondence with the generated call signature;
	// a variadic argument occupies only the final slice-typed slot.
	for i, parameter := range definition.Parameters {
		valid := parameter.Index == i && parameter.Type.Kind() != ""
		validVariadic := !parameter.Variadic || i == len(definition.Parameters)-1 && parameter.Type.Kind() == SliceKind
		if !valid || !validVariadic {
			return Signature{}, &Error{
				Code: InvalidSignature,
			}
		}
	}
	// 3. Require prepared result descriptors and actual interface memberships.
	for _, result := range definition.Results {
		if result.Kind() == "" {
			return Signature{}, &Error{
				Code: InvalidSignature,
			}
		}
	}
	for _, contract := range definition.Interfaces {
		if contract.Kind() != InterfaceKind {
			return Signature{}, &Error{
				Code: InvalidSignature,
			}
		}
	}
	// 4. A published Signature must not change when the compiler or caller reuses
	// its construction slices; business values are not stored in this model.
	definition.Interfaces = slices.Clone(definition.Interfaces)
	definition.Parameters = slices.Clone(definition.Parameters)
	definition.Results = slices.Clone(definition.Results)
	return Signature{
		definition: definition,
	}, nil
}

// Identity is shared by every exposed interface membership of this Bean method.
func (s Signature) Identity() MethodIdentity {
	return s.definition.Identity
}

// Name is the Go method name, independent of import aliases.
func (s Signature) Name() string {
	return s.definition.Identity.Name
}

// Parameters returns detached declaration slots without call-local values.
func (s Signature) Parameters() []Parameter {
	return slices.Clone(s.definition.Parameters)
}

// Annotations returns the immutable effective annotation query context.
func (s Signature) Annotations() annotation.MetadataContext {
	return s.definition.Metadata
}

// HasContext recognizes only the first standard context.Context declaration.
// Additional Context parameters remain business data.
func (s Signature) HasContext() bool {
	if len(s.definition.Parameters) == 0 {
		return false
	}
	value := s.definition.Parameters[0].Type
	return value.Kind() == InterfaceKind && value.PackagePath() == contextPackage && value.Name() == contextType
}

// HasError recognizes only the final standard error declaration.
// Other error-valued results remain part of the business tuple.
func (s Signature) HasError() bool {
	if len(s.definition.Results) == 0 {
		return false
	}
	value := s.definition.Results[len(s.definition.Results)-1]
	return value.Kind() == InterfaceKind && value.PackagePath() == "" && value.Name() == errorType
}

// Lookup delegates to the shared exact annotation query, including its ambiguity
// diagnostic and caller-owned value semantics.
func (s Signature) Lookup[T annotation.Annotation]() option.Option[T] {
	return annotation.Find[T](s.definition.Metadata)
}

// LookupAll preserves effective occurrence order and independent annotation values.
func (s Signature) LookupAll[T annotation.Annotation]() []T {
	return annotation.FindAll[T](s.definition.Metadata)
}

// Interfaces retains all exposed interface memberships of one logical method.
// Calling the same method through a different interface does not create a new ID.
func (s Signature) Interfaces() []TypeDescriptor {
	return slices.Clone(s.definition.Interfaces)
}

// Results describes declaration slots without exposing call-local business values.
func (s Signature) Results() []TypeDescriptor {
	return slices.Clone(s.definition.Results)
}
