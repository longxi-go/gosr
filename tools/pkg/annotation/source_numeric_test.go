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

package annotation

import (
	"go/types"
	"strings"
	"testing"

	core "github.com/longxi-go/gosr/pkg/annotation"
)

func TestNumericLiteralBounds(t *testing.T) {
	for _, test := range []struct {
		name    string
		text    string
		basic   types.BasicKind
		kind    core.ValueKind
		invalid bool
	}{
		{
			name:  "signed minimum",
			text:  "-128",
			basic: types.Int8,
			kind:  core.IntegerKind,
		},
		{
			name:  "signed maximum",
			text:  "+127",
			basic: types.Int8,
			kind:  core.IntegerKind,
		},
		{
			name:    "signed underflow",
			text:    "-129",
			basic:   types.Int8,
			kind:    core.IntegerKind,
			invalid: true,
		},
		{
			name:    "signed overflow",
			text:    "128",
			basic:   types.Int8,
			kind:    core.IntegerKind,
			invalid: true,
		},
		{
			name:  "unsigned maximum",
			text:  "0xff",
			basic: types.Uint8,
			kind:  core.IntegerKind,
		},
		{
			name:    "unsigned negative",
			text:    "-1",
			basic:   types.Uint8,
			kind:    core.IntegerKind,
			invalid: true,
		},
		{
			name:    "unsigned overflow",
			text:    "256",
			basic:   types.Uint8,
			kind:    core.IntegerKind,
			invalid: true,
		},
		{
			name:  "uint64 maximum",
			text:  "18446744073709551615",
			basic: types.Uint64,
			kind:  core.IntegerKind,
		},
		{
			name:    "uint64 overflow",
			text:    "18446744073709551616",
			basic:   types.Uint64,
			kind:    core.IntegerKind,
			invalid: true,
		},
		{
			name:  "target int maximum",
			text:  "2147483647",
			basic: types.Int,
			kind:  core.IntegerKind,
		},
		{
			name:    "target int overflow",
			text:    "2147483648",
			basic:   types.Int,
			kind:    core.IntegerKind,
			invalid: true,
		},
		{
			name:  "float32 finite",
			text:  "3.4e38",
			basic: types.Float32,
			kind:  core.FloatKind,
		},
		{
			name:    "float32 overflow",
			text:    "3.5e38",
			basic:   types.Float32,
			kind:    core.FloatKind,
			invalid: true,
		},
		{
			name:  "float64 finite",
			text:  "1.7e308",
			basic: types.Float64,
			kind:  core.FloatKind,
		},
		{
			name:    "float64 overflow",
			text:    "1.8e308",
			basic:   types.Float64,
			kind:    core.FloatKind,
			invalid: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := checkNumeric(test.text, types.Typ[test.basic], test.kind, types.SizesFor("gc", "386"))
			if test.invalid {
				if err == nil || !strings.Contains(err.Error(), "overflows") {
					t.Fatalf("out-of-range value accepted: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
