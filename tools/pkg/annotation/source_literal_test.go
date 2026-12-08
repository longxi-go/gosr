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
	"context"
	"strings"
	"testing"

	core "github.com/longxi-go/gosr/pkg/annotation"
	"github.com/longxi-go/gosr/tools/pkg/annotation"
)

func TestSourceLiteralDelimiters(t *testing.T) {
	dir := sourceFixture(t)
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name      string
		literal   string
		want      string
		invalid   bool
		shorthand bool
	}{
		{
			name:    "crossed parentheses",
			literal: "([)]",
			invalid: true,
		},
		{
			name:      "crossed shorthand delimiters",
			literal:   "([)]",
			invalid:   true,
			shorthand: true,
		},
		{
			name:    "crossed brackets",
			literal: "[(])",
			invalid: true,
		},
		{
			name:    "early closing delimiter",
			literal: "](",
			invalid: true,
		},
		{
			name:    "unterminated string",
			literal: `"open`,
			invalid: true,
		},
		{
			name:    "quoted delimiters",
			literal: `"([)],x"`,
			want:    "([)],x",
		},
		{
			name:    "raw quoted delimiters",
			literal: "`[(]),x`",
			want:    "[(]),x",
		},
		{
			name:    "nested balanced delimiters",
			literal: "([])",
			want:    "([])",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			marker := "+at:custom:audit.Audited:label="
			if test.shorthand {
				marker = "+at:ioc:Qualifier="
			}
			source := `package app
// +annotation:import:alias=audit,path="example.com/source/defs"
// ` + marker + test.literal + `
type Service struct{}
`
			file, group := parseSource(t, compiler, dir, source)
			usages, err := file.Parse(group, core.StructTarget)
			if test.invalid {
				if err == nil || !strings.Contains(err.Error(), "unbalanced annotation literal") {
					t.Fatalf("malformed delimiters accepted: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got, _ := usages[0].Attributes[0].Value.Scalar()
			if got != test.want {
				t.Fatalf("literal = %q, want %q", got, test.want)
			}
		})
	}
}
