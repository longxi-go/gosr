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

package annotation_test

import (
	"testing"

	"github.com/longxi-go/gosr/pkg/annotation"
)

func TestValuesPreserveSuppliedZeroForms(t *testing.T) {
	zero, err := annotation.Integer("0")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name     string
		value    annotation.Value
		kind     annotation.ValueKind
		scalar   string
		isScalar bool
	}{
		{
			"false",
			annotation.Bool(false),
			annotation.BoolKind,
			"false",
			true,
		},
		{
			"zero",
			zero,
			annotation.IntegerKind,
			"0",
			true,
		},
		{
			"empty string",
			annotation.String(""),
			annotation.StringKind,
			"",
			true,
		},
		{
			"empty list",
			annotation.List(),
			annotation.ListKind,
			"",
			false,
		},
		{
			"absent",
			annotation.Value{},
			annotation.InvalidKind,
			"",
			false,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.value.Kind() != test.kind {
				t.Fatalf("kind = %v, want %v", test.value.Kind(), test.kind)
			}
			text, ok := test.value.Scalar()
			if text != test.scalar || ok != test.isScalar {
				t.Fatalf("Scalar = (%q, %v), want (%q, %v)", text, ok, test.scalar, test.isScalar)
			}
		})
	}
}

func TestNumericValuesPreservePrecisionAndRejectExpressions(t *testing.T) {
	tests := []struct {
		text    string
		integer bool
		valid   bool
	}{
		{
			"123456789012345678901234567890",
			true,
			true,
		},
		{
			"-0xF_F",
			true,
			true,
		},
		{
			"+0b10",
			true,
			true,
		},
		{
			"-1.25e1000",
			false,
			true,
		},
		{
			"0x1.fp2",
			false,
			true,
		},
		{
			"0.0",
			false,
			true,
		},
		{
			"1",
			false,
			true,
		},
		{
			"-0x1",
			false,
			true,
		},
		{
			"0x1.0",
			false,
			false,
		},
		{
			"0x1.0p",
			false,
			false,
		},
		{
			"0x1.0/*comment*/",
			false,
			false,
		},
		{
			"1_._5",
			false,
			false,
		},
		{
			"",
			true,
			false,
		},
		{
			"1 + 2",
			true,
			false,
		},
		{
			" 1",
			true,
			false,
		},
		{
			"1.0",
			true,
			false,
		},
		{
			"NaN",
			false,
			false,
		},
		{
			"false",
			false,
			false,
		},
		{
			"+-1",
			true,
			false,
		},
		{
			"--1",
			true,
			false,
		},
		{
			"+ 1",
			true,
			false,
		},
		{
			"+-1.5",
			false,
			false,
		},
	}
	for _, test := range tests {
		t.Run(test.text, func(t *testing.T) {
			var value annotation.Value
			var err error
			if test.integer {
				value, err = annotation.Integer(test.text)
			} else {
				value, err = annotation.Float(test.text)
			}
			if (err == nil) != test.valid {
				t.Fatalf("valid = %v, error = %v", test.valid, err)
			}
			if !test.valid {
				if value.Kind() != annotation.InvalidKind {
					t.Fatal("invalid numeric input returned usable value")
				}
				return
			}
			text, ok := value.Scalar()
			if !ok || text != test.text {
				t.Fatalf("numeric spelling lost: %q, %v", text, ok)
			}
		})
	}
}

func TestListDetachesInputAndReturnedValues(t *testing.T) {
	original := []annotation.Value{annotation.List(annotation.String("before"))}
	value := annotation.List(original...)
	original[0] = annotation.String("changed")
	result := value.Items()
	result[0] = annotation.String("changed again")
	nested := value.Items()[0].Items()
	nested[0] = annotation.String("nested change")
	text, ok := value.Items()[0].Items()[0].Scalar()
	if !ok || text != "before" {
		t.Fatalf("value mutated through list storage: %q", text)
	}
	if annotation.String("x").Items() != nil {
		t.Fatal("scalar exposed list storage")
	}
}

func TestTypeReferenceRetainsCompositeExpressionAndNamedIdentity(t *testing.T) {
	tests := []annotation.TypeRef{
		{
			Expression: "map[string]*api.Service",
		},
		{
			Expression:  "api.Service",
			PackagePath: "example.com/api",
			Name:        "Service",
		},
		{
			Expression: "[]func() error",
		},
	}
	for _, want := range tests {
		value := annotation.Reference(want)
		got, ok := value.Reference()
		if !ok || got != want || value.Kind() != annotation.TypeRefKind {
			t.Fatalf("reference = %#v, %v", got, ok)
		}
		if _, ok := value.Scalar(); ok {
			t.Fatal("semantic type reference became an ordinary string")
		}
	}
	if _, ok := annotation.String("api.Service").Reference(); ok {
		t.Fatal("string was treated as a semantic type reference")
	}
}
