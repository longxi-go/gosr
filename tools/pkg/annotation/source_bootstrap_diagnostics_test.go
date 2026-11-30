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
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"golang.org/x/tools/go/packages"
)

func TestCompilerSummaryDefersOnlyApplicationDiagnostics(t *testing.T) {
	const path = "/module/schema.go"
	fset := token.NewFileSet()
	source, err := parser.ParseFile(fset, path, "package schema\ntype Definition struct { Value int }\nfunc Build() { Missing() }\n", 0)
	if err != nil {
		t.Fatal(err)
	}
	pkg := &packages.Package{
		PkgPath: "example.org/schema",
		GoFiles: []string{path},
		Fset:    fset,
		Syntax:  []*ast.File{source},
	}
	const header = "# example.org/schema\n"
	const body = "./schema.go:3:16: missing application method\n"
	for _, test := range []struct {
		name     string
		summary  string
		deferred bool
	}{
		{
			name:     "body",
			summary:  header + body,
			deferred: true,
		},
		{
			name:     "compiler details",
			summary:  header + body + "\thave ()\n\twant (int)\n",
			deferred: true,
		},
		{
			name:    "orphan detail",
			summary: header + "\thave ()\n" + body,
		},
		{
			name:    "schema declaration",
			summary: header + body + "./schema.go:2:32: invalid field type\n",
		},
		{
			name:    "unpositioned failure",
			summary: header + body + "compiler failed\n",
		},
		{
			name:    "foreign file",
			summary: header + body + "../other/schema.go:3:16: unknown\n",
		},
		{
			name:    "foreign package",
			summary: "# example.org/other\n" + body,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			actual := ignorableApplicationDiagnostic(pkg, packages.Error{
				Kind: packages.ListError,
				Msg:  test.summary,
			})
			if actual != test.deferred {
				t.Fatalf("deferred = %v, want %v", actual, test.deferred)
			}
		})
	}
}
