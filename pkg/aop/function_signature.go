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
)

const errorType = "error"

// FunctionSignatureDefinition carries compiler-produced method declaration data.
// Its slices are copied before they become part of a FunctionSignature.
type FunctionSignatureDefinition struct {
	Identity   MethodIdentity
	HasContext bool
	Parameters []Parameter
	Interfaces []TypeDescriptor
	Results    []TypeDescriptor
	Metadata   annotation.MetadataContext
}

// FunctionSignature is Gosr's immutable implementation of Signature.
// Construct it with NewFunctionSignature to validate and detach declaration data.
type FunctionSignature struct {
	definition FunctionSignatureDefinition
}

var _ Signature = FunctionSignature{}

// NewFunctionSignature validates compiler-produced declaration data and isolates
// its sequences. Schema semantics and Go type compatibility remain static
// compiler duties. Parameter indexes must be contiguous and only the final slot
// may be variadic.
func NewFunctionSignature(definition FunctionSignatureDefinition) (FunctionSignature, error) {
	// 1. Reject an incomplete logical method identity before inspecting slots.
	if definition.Identity.BeanID == "" || !token.IsIdentifier(definition.Identity.Name) || definition.Identity.Name == "_" {
		return FunctionSignature{}, &Error{
			Code: InvalidSignature,
		}
	}
	// 2. Preserve positional correspondence with the generated call signature;
	// a variadic argument occupies only the final slice-typed slot.
	for i, parameter := range definition.Parameters {
		valid := parameter.Index == i && parameter.Type.Kind() != ""
		validVariadic := !parameter.Variadic || i == len(definition.Parameters)-1 && parameter.Type.Kind() == SliceKind
		if !valid || !validVariadic {
			return FunctionSignature{}, &Error{
				Code: InvalidSignature,
			}
		}
	}
	// 3. Require prepared result descriptors and actual interface memberships.
	for _, result := range definition.Results {
		if result.Kind() == "" {
			return FunctionSignature{}, &Error{
				Code: InvalidSignature,
			}
		}
	}
	for _, contract := range definition.Interfaces {
		if contract.Kind() != InterfaceKind {
			return FunctionSignature{}, &Error{
				Code: InvalidSignature,
			}
		}
	}
	// 4. A published signature must not change when the compiler or caller reuses
	// its construction slices; business values are not stored in this model.
	definition.Interfaces = slices.Clone(definition.Interfaces)
	definition.Parameters = slices.Clone(definition.Parameters)
	definition.Results = slices.Clone(definition.Results)
	return FunctionSignature{
		definition: definition,
	}, nil
}

// Identity is shared by every exposed interface membership of this Bean method.
func (s FunctionSignature) Identity() MethodIdentity {
	return s.definition.Identity
}

// Name is the Go method name, independent of import aliases.
func (s FunctionSignature) Name() string {
	return s.definition.Identity.Name
}

// Parameters returns detached declaration slots without call-local values.
func (s FunctionSignature) Parameters() []Parameter {
	return slices.Clone(s.definition.Parameters)
}

// Annotations returns the immutable effective annotation query context.
func (s FunctionSignature) Annotations() annotation.MetadataContext {
	return s.definition.Metadata
}

// HasContext recognizes only the first standard context.Context declaration.
// Additional Context parameters remain business data.
func (s FunctionSignature) HasContext() bool {
	return s.definition.HasContext
}

// HasError recognizes only the final standard error declaration.
// Other error-valued results remain part of the business tuple.
func (s FunctionSignature) HasError() bool {
	if len(s.definition.Results) == 0 {
		return false
	}
	value := s.definition.Results[len(s.definition.Results)-1]
	return value.Kind() == InterfaceKind && value.PackagePath() == "" && value.Name() == errorType
}

// Interfaces retains all exposed interface memberships of one logical method.
// Calling the same method through a different interface does not create a new ID.
func (s FunctionSignature) Interfaces() []TypeDescriptor {
	return slices.Clone(s.definition.Interfaces)
}

// Results describes declaration slots without exposing call-local business values.
func (s FunctionSignature) Results() []TypeDescriptor {
	return slices.Clone(s.definition.Results)
}
