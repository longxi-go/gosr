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

var _ aop.Signature = aop.FunctionSignature{}

var _ aop.Signature = signatureWrapper{}

type signatureWrapper struct {
	aop.Signature
}

func TestFunctionSignatureImplementsTheSignatureContract(t *testing.T) {
	function, err := aop.NewFunctionSignature(aop.FunctionSignatureDefinition{
		Identity: aop.MethodIdentity{
			BeanID: "orders",
			Name:   "Get",
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	var signature aop.Signature = function
	if signature.Name() != "Get" {
		t.Fatalf("signature name = %q, want Get", signature.Name())
	}
	if got := aop.Lookup[signatureContractAnnotation](signature); got.IsSome() {
		t.Fatal("lookup found an annotation on an empty signature")
	}
	if got := aop.LookupAll[signatureContractAnnotation](signature); len(got) != 0 {
		t.Fatalf("lookup all returned %d annotations, want 0", len(got))
	}
}

func TestAnnotationLookupTreatsNilSignatureAsMissingMetadata(t *testing.T) {
	var signature aop.Signature
	if got := aop.Lookup[signatureContractAnnotation](signature); got.IsSome() {
		t.Fatal("lookup found an annotation on a nil signature")
	}
	if got := aop.LookupAll[signatureContractAnnotation](signature); len(got) != 0 {
		t.Fatalf("lookup all returned %d annotations for a nil signature", len(got))
	}
}

// audited identifies an annotation type used to compile-check package-level queries.
type signatureContractAnnotation struct{}

func (signatureContractAnnotation) Identity() annotation.Identity {
	return annotation.Identity{
		PackagePath: "example.com/audit",
		Name:        "Audited",
	}
}
