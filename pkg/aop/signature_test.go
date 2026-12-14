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
	"testing"

	"github.com/longxi-go/gosr/pkg/annotation"

	"github.com/longxi-go/gosr/pkg/aop"
)

func descriptor(t *testing.T, definition aop.TypeDefinition) aop.TypeDescriptor {
	t.Helper()
	value, err := aop.NewType(definition)
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func TestCrossPackageSignatureQueryAndDetachment(t *testing.T) {
	usage := annotation.Usage{
		Definition: annotation.Identity{
			PackagePath: "example.com/shop/audit",
			Name:        "Audited",
		},
	}
	metadata, err := annotation.NewMetadata(annotation.NewRecord(usage, func() audited {
		return audited{
			Action: "order.read",
		}
	}))
	if err != nil {
		t.Fatal(err)
	}
	contextType := descriptor(t, aop.TypeDefinition{
		Kind:        aop.InterfaceKind,
		PackagePath: "context",
		Name:        "Context",
		Display:     "context.Context",
	})
	errorType := descriptor(t, aop.TypeDefinition{
		Kind:    aop.InterfaceKind,
		Name:    "error",
		Display: "error",
	})
	parameters := []aop.Parameter{
		{
			Index: 0,
			Name:  "ctx",
			Type:  contextType,
		},
	}
	results := []aop.TypeDescriptor{errorType}
	signature, err := aop.NewFunctionSignature(aop.FunctionSignatureDefinition{
		Identity: aop.MethodIdentity{
			BeanID: "orders",
			Name:   "Get",
		},
		HasContext: true,
		Parameters: parameters,
		Results:    results,
		Metadata:   metadata,
	})
	if err != nil {
		t.Fatal(err)
	}
	parameters[0].Name = "mutated"
	results[0] = contextType
	copy := signature.Parameters()
	if len(copy) != 1 {
		t.Fatal("constructed signature lost its parameter description")
	}
	copy[0].Name = "mutated-again"
	if signature.Name() != "Get" || signature.Parameters()[0].Name != "ctx" {
		t.Fatal("signature identity or parameters leaked mutable input")
	}
	if !signature.HasContext() || !signature.HasError() {
		t.Fatal("leading/trailing channels were lost")
	}
	var methodSignature aop.Signature = signature
	if aop.Lookup[*audited](methodSignature).Unwrap().Action != "order.read" {
		t.Fatal("typed lookup failed")
	}
}

func TestNonLeadingContextAndNonTrailingErrorAreBusinessData(t *testing.T) {
	contextType := descriptor(t, aop.TypeDefinition{
		Kind:        aop.InterfaceKind,
		PackagePath: "context",
		Name:        "Context",
		Display:     "context.Context",
	})
	errorType := descriptor(t, aop.TypeDefinition{
		Kind:    aop.InterfaceKind,
		Name:    "error",
		Display: "error",
	})
	text := descriptor(t, aop.TypeDefinition{
		Kind:    aop.StringKind,
		Name:    "string",
		Display: "string",
	})
	signature, err := aop.NewFunctionSignature(aop.FunctionSignatureDefinition{
		Identity: aop.MethodIdentity{
			BeanID: "orders",
			Name:   "Compare",
		},
		Parameters: []aop.Parameter{
			{
				Index: 0,
				Type:  text,
			},
			{
				Index: 1,
				Type:  contextType,
			},
		},
		Results: []aop.TypeDescriptor{errorType, text},
	})
	if err != nil {
		t.Fatal(err)
	}
	if signature.HasContext() || signature.HasError() {
		t.Fatal("noncanonical positions became framework channels")
	}
}

func TestInvalidSignaturePreparation(t *testing.T) {
	for _, definition := range []aop.FunctionSignatureDefinition{
		{},
		{
			Identity: aop.MethodIdentity{
				BeanID: "orders",
				Name:   "Get",
			},
			Parameters: []aop.Parameter{
				{
					Index: 1,
				},
			},
		},
		{
			Identity: aop.MethodIdentity{
				BeanID: "orders",
				Name:   "Get",
			},
			Parameters: []aop.Parameter{
				{
					Index:    0,
					Variadic: true,
				},
			},
		},
	} {
		if _, err := aop.NewFunctionSignature(definition); err == nil {
			t.Fatal("invalid static description accepted")
		}
	}
}

// Identity must never execute during a typed query.
type audited struct {
	Action string
}

func (audited) Identity() annotation.Identity {
	panic("query executed an annotation identity method")
}

func TestSignatureRetainsIndependentInterfaceAndResultMetadata(t *testing.T) {
	contract := descriptor(t, aop.TypeDefinition{
		Kind:        aop.InterfaceKind,
		Name:        "Orders",
		PackagePath: "example.com/shop/orders",
		Display:     "orders.Orders",
	})
	result := descriptor(t, aop.TypeDefinition{
		Kind:    aop.StringKind,
		Name:    "string",
		Display: "string",
	})
	interfaces := []aop.TypeDescriptor{contract}
	results := []aop.TypeDescriptor{result}
	signature, err := aop.NewFunctionSignature(aop.FunctionSignatureDefinition{
		Identity: aop.MethodIdentity{
			BeanID: "orders",
			Name:   "Name",
		},
		Interfaces: interfaces,
		Results:    results,
	})
	if err != nil {
		t.Fatal(err)
	}
	interfaces[0] = result
	results[0] = contract
	signature.Interfaces()[0] = result
	signature.Results()[0] = contract
	if signature.Interfaces()[0].Name() != "Orders" || signature.Results()[0].Name() != "string" {
		t.Fatal("signature declaration metadata shared writable input or output")
	}
}

func TestInvalidTypeAndVariadicDescriptionsAreRejected(t *testing.T) {
	for _, definition := range []aop.TypeDefinition{
		{},
		{
			Kind:    "unknown",
			Display: "unknown",
		},
		{
			Kind:    aop.StringKind,
			Display: "string",
			Name:    "not-a-name",
		},
		{
			Kind:        aop.InterfaceKind,
			Display:     "Orders",
			Name:        "Orders",
			PackagePath: "../orders",
		},
	} {
		if _, err := aop.NewType(definition); err == nil {
			t.Fatalf("invalid descriptor accepted: %+v", definition)
		}
	}
	text := descriptor(t, aop.TypeDefinition{
		Kind:    aop.StringKind,
		Display: "string",
	})
	_, err := aop.NewFunctionSignature(aop.FunctionSignatureDefinition{
		Identity: aop.MethodIdentity{
			BeanID: "orders",
			Name:   "Get",
		},
		Parameters: []aop.Parameter{
			{
				Index:    0,
				Type:     text,
				Variadic: true,
			},
		},
	})
	if err == nil {
		t.Fatal("variadic declaration did not require a slice parameter")
	}
}
