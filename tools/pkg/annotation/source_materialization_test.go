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
	"fmt"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	core "github.com/longxi-go/gosr/pkg/annotation"
	"github.com/longxi-go/gosr/pkg/codegen/imports"
	"github.com/longxi-go/gosr/tools/pkg/annotation"
)

func materializationFixture(t *testing.T) (string, string) {
	t.Helper()
	dir := sourceFixture(t)
	for _, name := range []string{"schemas", "app", "query_test"} {
		source, err := os.ReadFile(filepath.Join("testdata", "materialization", name+".go.tmpl"))
		if err != nil {
			t.Fatal(err)
		}
		target := filepath.Join(dir, name+".go")
		if name == "schemas" {
			target = filepath.Join(dir, "defs", "defs.go")
		}
		writeTestFile(t, target, string(source))
	}
	source, err := os.ReadFile(filepath.Join(dir, "app.go"))
	if err != nil {
		t.Fatal(err)
	}
	return dir, string(source)
}

func TestMaterializeCompilesTypedIsolatedValues(t *testing.T) {
	dir, source := materializationFixture(t)
	verifyMaterializedProgram(t, dir, source, "")
}

func verifyMaterializedProgram(t *testing.T, dir, source, wantError string) {
	t.Helper()
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	file, group := parseSource(t, compiler, dir, source)
	usages, err := file.Parse(group, core.StructTarget)
	if err != nil {
		t.Fatal(err)
	}
	set := imports.New("example.com/source", materializationImportAlias)
	model, err := compiler.Materialize(annotation.MaterializeOptions{
		Usages:       usages,
		PackagePath:  "example.com/source",
		ReaderPrefix: "readAnnotation",
		Imports:      set,
	})
	if wantError != "" {
		if err == nil || !strings.Contains(err.Error(), wantError) {
			t.Fatalf("expected %q, got %v", wantError, err)
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	bindings, err := set.List()
	if err != nil {
		t.Fatal(err)
	}
	var generated strings.Builder
	generated.WriteString("package app\nimport (\n")
	for _, binding := range bindings {
		fmt.Fprintf(&generated, "%s %s\n", binding.Alias, strconv.Quote(binding.Path))
	}
	generated.WriteString(")\n")
	for _, declaration := range model.Declarations {
		generated.WriteString(declaration)
	}
	fmt.Fprintf(&generated, "var generatedRecords = []annotation.Record{%s}\n", strings.Join(model.Records, ",\n"))
	writeTestFile(t, filepath.Join(dir, "zz_values.gen.go"), generated.String())
	command := exec.Command("go", "test", "./...")
	command.Dir = dir
	command.Env = append(os.Environ(), "GOWORK=off")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("generated source failed: %v\n%s\n%s", err, output, generated.String())
	}
}

func materializationImportAlias(_ string, name string, index int) string {
	if name == "annotation" {
		return name
	}
	return name + strconv.Itoa(index)
}

func TestMaterializeRejectsUnusableOwnerMethods(t *testing.T) {
	cases := []struct {
		name   string
		method string
	}{
		{
			name:   "missing",
			method: "func unused() annotation.Identity",
		},
		{
			name:   "pointer only",
			method: "func (*Audited) Identity() annotation.Identity",
		},
		{
			name:   "wrong result",
			method: "func (Audited) Identity() string",
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			dir, source := materializationFixture(t)
			path := filepath.Join(dir, "defs", "defs.go")
			original, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			updated := strings.Replace(string(original), "func (Audited) Identity() annotation.Identity", test.method, 1)
			writeTestFile(t, path, updated)
			compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
				Dir: dir,
			})
			if err != nil {
				t.Fatal(err)
			}
			file, group := parseSource(t, compiler, dir, source)
			usages, err := file.Parse(group, core.StructTarget)
			if err != nil {
				t.Fatal(err)
			}
			_, err = compiler.Materialize(annotation.MaterializeOptions{
				Usages:       usages,
				PackagePath:  "example.com/source",
				ReaderPrefix: "read",
				Imports:      imports.New("example.com/source", nil),
			})
			if err == nil || !strings.Contains(err.Error(), "value-receiver Identity()") {
				t.Fatalf("missing owner diagnostic: %v", err)
			}
		})
	}
}

func TestMaterializedTypeSpellings(t *testing.T) {
	cases := []struct {
		name, from, to, wantError string
	}{
		{
			name: "exported alias",
			from: "type Labels []privateLabel",
			to:   "type privateLabels []privateLabel\ntype Labels = privateLabels",
		},
		{
			name: "private alias",
			from: "Names Labels",
			to:   "Names privateAlias",
		},
		{
			name: "private generic argument",
			from: "type Labels []privateLabel",
			to:   "type GenericLabels[T ~string] []T\ntype Labels GenericLabels[privateLabel]",
		},
		{
			name:      "inaccessible generic spelling",
			from:      "Names Labels",
			to:        "Names GenericLabels[privateLabel]",
			wantError: "inaccessible type",
		},
		{
			name: "private reference alias",
			from: "ValueType annotation.TypeRef",
			to:   "ValueType referenceAlias",
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			dir, source := materializationFixture(t)
			path := filepath.Join(dir, "defs", "defs.go")
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			updated := strings.Replace(string(data), test.from, test.to, 1)
			updated += "\ntype privateAlias = Labels\ntype referenceAlias = annotation.TypeRef\n"
			if test.name == "inaccessible generic spelling" {
				updated += "type GenericLabels[T ~string] []T\n"
			}
			writeTestFile(t, path, updated)
			verifyMaterializedProgram(t, dir, source, test.wantError)
		})
	}
}

func TestMaterializedProvenanceIsStableAcrossSourceDirectories(t *testing.T) {
	var previous string
	for range 2 {
		dir, source := materializationFixture(t)
		compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
			Dir: dir,
		})
		if err != nil {
			t.Fatal(err)
		}
		file, group := parseSource(t, compiler, dir, source)
		usages, err := file.Parse(group, core.StructTarget)
		if err != nil {
			t.Fatal(err)
		}
		usages[0].Sources = []token.Position{usages[0].Position, usages[0].Attributes[0].Position}
		model, err := compiler.Materialize(annotation.MaterializeOptions{
			Usages:       usages,
			PackagePath:  "example.org/generated",
			ReaderPrefix: "read",
			Imports:      imports.New("example.com/source", nil),
		})
		if err != nil {
			t.Fatal(err)
		}
		declaration := strings.Join(model.Declarations, "\n")
		if strings.Contains(declaration, dir) {
			t.Fatal("materialized annotation embeds an absolute checkout directory")
		}
		if !strings.Contains(declaration, "example.com/source/app.go") || !strings.Contains(declaration, "example.com/source/defs/defs.go") {
			t.Fatal("portable positions lost the declaring package")
		}
		if previous != "" && declaration != previous {
			t.Fatal("relocated sources changed materialized bytes")
		}
		previous = declaration
	}
}

func TestMaterializedPositionsResolveUnborrowedSubpackage(t *testing.T) {
	dir, source := materializationFixture(t)
	nested := filepath.Join(dir, "nested")
	writeTestFile(t, filepath.Join(nested, "app.go"), source)
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	file, group := parseSource(t, compiler, nested, source)
	usages, err := file.Parse(group, core.StructTarget)
	if err != nil {
		t.Fatal(err)
	}
	model, err := compiler.Materialize(annotation.MaterializeOptions{
		Usages:       usages,
		PackagePath:  "example.com/source/nested",
		ReaderPrefix: "read",
		Imports:      imports.New("example.com/source/nested", nil),
	})
	if err != nil {
		t.Fatal(err)
	}
	declaration := strings.Join(model.Declarations, "\n")
	if !strings.Contains(declaration, "example.com/source/nested/app.go") || strings.Contains(declaration, dir) {
		t.Fatal("subpackage source identity is not portable")
	}
}
