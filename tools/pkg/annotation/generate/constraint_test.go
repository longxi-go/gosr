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

package generate

import (
	"go/parser"
	"go/token"
	"testing"
)

func TestOwnerConstraintPreservesFilenameAndBuildExpressions(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   string
	}{
		{
			name:   "schema_windows_amd64.go",
			source: "package p",
			want:   "windows && amd64",
		},
		{
			name:   "schema_linux.go",
			source: "//go:build feature\n\npackage p",
			want:   "(feature) && (linux)",
		},
		{
			name:   "schema.go",
			source: "// +build feature\n\npackage p",
			want:   "feature",
		},
		{
			name:   "schema.go",
			source: "package p",
			want:   "",
		},
	}
	for _, test := range cases {
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, test.name, test.source, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		got, err := sourceConstraint(sourceFile{
			path: test.name,
			ast:  file,
		})
		if err != nil || got != test.want {
			t.Fatalf("%s: got %q, want %q: %v", test.name, got, test.want, err)
		}
	}
}
