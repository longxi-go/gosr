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
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	core "github.com/longxi-go/gosr/pkg/annotation"
	"github.com/longxi-go/gosr/tools/pkg/annotation"
)

func TestLocalAnnotationReferences(t *testing.T) {
	dir := sourceFixture(t)
	schema, err := os.ReadFile("testdata/local/schema.go.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(dir, "schema.go"), string(schema))
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, reference := range []string{"Audited", "self.Audited", "example.com/source.Audited"} {
		file, group := parseSource(t, compiler, dir, "package app\n// +annotation:import:alias=self,path=\"example.com/source\"\n// +at:custom:"+reference+"=\"orders\"\ntype Service struct{}")
		usages, err := file.Parse(group, core.StructTarget)
		if err != nil {
			t.Fatal(err)
		}
		if len(usages) != 1 || usages[0].Definition != (core.Identity{
			PackagePath: "example.com/source",
			Name:        "Audited",
		}) {
			t.Fatalf("wrong local identity: %#v", usages)
		}
		attribute := usages[0].Attributes[0]
		value, _ := attribute.Value.Scalar()
		if attribute.Name != "value" || value != "orders" || !attribute.Present {
			t.Fatalf("lost local metadata: %#v", attribute)
		}
	}
	file, group := parseSource(t, compiler, dir, "package app\n// +annotation:import:alias=self,path=\"example.com/source\"\n// +at:custom:Audited\n// +at:custom:self.Audited\ntype Service struct{}")
	if _, err := file.Parse(group, core.StructTarget); err == nil || !strings.Contains(err.Error(), "duplicate annotation") {
		t.Fatalf("local alias bypassed duplicate validation: %v", err)
	}
	// No import declaration is required for current-package names.
	file, group = parseSource(t, compiler, dir, "package app\n// +at:custom:Audited\ntype Service struct{}")
	if _, err := file.Parse(group, core.StructTarget); err != nil {
		t.Fatal(err)
	}
}

func TestLocalAnnotationDoesNotSearchImportedPackages(t *testing.T) {
	dir := sourceFixture(t)
	schema, err := os.ReadFile("testdata/local/schema.go.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(dir, "schema.go"), strings.Replace(string(schema), "type Audited struct", "type LocalAudited struct", 1))
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		reference, problem string
	}{
		{
			"Missing",
			"not found",
		},
		{
			"Audited",
			"not found",
		},
		{
			"Ordinary",
			"not an annotation Definition",
		},
		{
			"Primary",
			"not found",
		},
	} {
		file, group := parseSource(t, compiler, dir, "package app\n// +annotation:import:alias=self,path=\"example.com/source/defs\"\n// +at:custom:"+test.reference+"\ntype Service struct{}")
		if _, err := file.Parse(group, core.StructTarget); err == nil || !strings.Contains(err.Error(), test.problem) {
			t.Fatalf("%s: expected %q, got %v", test.reference, test.problem, err)
		}
	}
	// self remains an ordinary explicit alias and may point to another package.
	file, group := parseSource(t, compiler, dir, "package app\n// +annotation:import:alias=self,path=\"example.com/source/defs\"\n// +at:custom:self.Audited:label=foreign\ntype Service struct{}")
	usages, err := file.Parse(group, core.StructTarget)
	if err != nil {
		t.Fatal(err)
	}
	if usages[0].Definition.PackagePath != "example.com/source/defs" {
		t.Fatalf("self was reserved: %#v", usages)
	}
	file, group = parseSource(t, compiler, dir, "package app\n// +at:custom:self.Audited\ntype Service struct{}")
	if _, err := file.Parse(group, core.StructTarget); err == nil || !strings.Contains(err.Error(), "unresolved annotation alias self") {
		t.Fatalf("alias leaked across files: %v", err)
	}
}

func TestLocalAnnotationUsesPhysicalSourceLocation(t *testing.T) {
	dir := sourceFixture(t)
	schema, err := os.ReadFile("testdata/local/schema.go.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(dir, "schema.go"), string(schema))
	writeTestFile(t, filepath.Join(dir, "foreign", "schema.go"), strings.Replace(string(schema), "package app", "package foreign", 1))
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name, filename, directive string
	}{
		{
			"physical package despite line directive",
			filepath.Join(dir, "app.go"),
			"//line " + filepath.ToSlash(filepath.Join(dir, "foreign", "app.go")) + ":1\n",
		},
		{
			"relative file under invocation directory",
			"app.go",
			"",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			positions := token.NewFileSet()
			syntax, err := parser.ParseFile(positions, test.filename, test.directive+"package app\n// +at:custom:Audited\ntype Service struct{}", parser.ParseComments)
			if err != nil {
				t.Fatal(err)
			}
			file, err := compiler.File(positions, syntax)
			if err != nil {
				t.Fatal(err)
			}
			usages, err := file.Parse(syntax.Decls[0].(*ast.GenDecl).Doc, core.StructTarget)
			if err != nil {
				t.Fatal(err)
			}
			if len(usages) != 1 || usages[0].Definition.PackagePath != "example.com/source" {
				t.Fatalf("nonphysical package selected: %#v", usages)
			}
		})
	}
}
