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
	"errors"
	"io"
	"testing"

	"github.com/longxi-go/gosr/pkg/aop"
)

func TestValueDistinguishesZeroFromTypedNil(t *testing.T) {
	var zero aop.Value
	if _, err := aop.ValueAs[*string](zero); !errors.Is(err, &aop.Error{
		Code: aop.InvalidValue,
	}) {
		t.Fatalf("zero Value error = %v, want InvalidValue", err)
	}

	var pointer *string
	pointerValue := aop.ValueOf(pointer)
	gotPointer, err := aop.ValueAs[*string](pointerValue)
	if err != nil {
		t.Fatalf("read typed nil pointer: %v", err)
	}
	if gotPointer != nil {
		t.Fatal("typed nil pointer became non-nil")
	}

	var reader io.Reader
	interfaceValue := aop.ValueOf[io.Reader](reader)
	gotReader, err := aop.ValueAs[io.Reader](interfaceValue)
	if err != nil {
		t.Fatalf("read typed nil interface: %v", err)
	}
	if gotReader != nil {
		t.Fatal("typed nil interface became non-nil")
	}
	if _, err := aop.ValueAs[io.Closer](interfaceValue); !errors.Is(err, &aop.Error{
		Code: aop.InvalidValue,
	}) {
		t.Fatalf("incompatible nil interface error = %v, want InvalidValue", err)
	}
}

func TestArgumentWithValueKeepsDeclarationMetadata(t *testing.T) {
	stringType, err := aop.NewType(aop.TypeDefinition{
		Kind:    aop.StringKind,
		Name:    "string",
		Display: "string",
	})
	if err != nil {
		t.Fatal(err)
	}
	parameter := aop.Parameter{
		Index: 0,
		Name:  "orderID",
		Type:  stringType,
	}
	original := aop.NewArgument(parameter, aop.ValueOf("before"))
	replacement := original.WithValue(aop.ValueOf("after"))

	if original.Parameter().Name != "orderID" || replacement.Parameter().Index != 0 {
		t.Fatal("replacing the value changed parameter declaration metadata")
	}
	originalValue, err := aop.ValueAs[string](original.Value())
	if err != nil {
		t.Fatal(err)
	}
	replacementValue, err := aop.ValueAs[string](replacement.Value())
	if err != nil {
		t.Fatal(err)
	}
	if originalValue != "before" || replacementValue != "after" {
		t.Fatalf("argument values = (%q, %q), want (before, after)", originalValue, replacementValue)
	}
}
