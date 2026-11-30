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
	"errors"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	core "github.com/longxi-go/gosr/pkg/annotation"
	"github.com/longxi-go/gosr/tools/pkg/annotation"
	"golang.org/x/tools/go/packages"
)

func checkedSourceFixture(t *testing.T) (string, []*packages.Package) {
	t.Helper()
	dir := sourceFixture(t)
	for name, destination := range map[string]string{
		"schemas.go.tmpl": "defs/defs.go",
		"other.go.tmpl":   "other/other.go",
		"values.go.tmpl":  "values/values.gen.go",
		"app.go.tmpl":     "app.go",
	} {
		input, err := os.ReadFile(filepath.Join("testdata", "cache", name))
		if err != nil {
			t.Fatal(err)
		}
		writeTestFile(t, filepath.Join(dir, destination), string(input))
	}
	loaded, err := packages.Load(&packages.Config{
		Dir:  dir,
		Mode: packages.LoadAllSyntax | packages.NeedModule | packages.NeedTypesSizes,
	}, ".")
	if err != nil || packages.PrintErrors(loaded) != 0 {
		t.Fatalf("checked source: %v", err)
	}
	return dir, loaded
}

func parseCachedSchema(t *testing.T, compiler *annotation.SourceCompiler, dir string) {
	t.Helper()
	file, comments := parseSource(t, compiler, dir, `package app
// +at:annotation:example.com/source/defs.Cached
type App struct{}
`)
	usages, err := file.Parse(comments, core.StructTarget)
	if err != nil {
		t.Fatal(err)
	}
	reference, ok := usages[0].Attributes[0].Value.Reference()
	if !ok || reference.Expression != "example.com/source/values.Value" {
		t.Fatalf("default reference = %#v", reference)
	}
}

func TestSourceScopesReuseCheckedGraphAndIsolateInputs(t *testing.T) {
	dir, loaded := checkedSourceFixture(t)
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir:      dir,
		Packages: loaded,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Every required package is already checked. A hidden Go subprocess is a
	// regression even if it eventually returns the same parsed annotations.
	t.Setenv("PATH", t.TempDir())
	noisy := compiler.Scope()
	file, comments := parseSource(t, noisy, dir, `package app
// +at:annotation:example.com/source/other.Other
type OtherApp struct{}
`)
	if _, err := file.Parse(comments, core.StructTarget); err != nil {
		t.Fatal(err)
	}
	// Prime Cached after an unrelated usage in the same scope. Its cached
	// provenance must not inherit that scope's earlier input inventory.
	parseCachedSchema(t, noisy, dir)
	first := compiler.Scope()
	parseCachedSchema(t, first, dir)
	second := compiler.Scope()
	parseCachedSchema(t, second, dir)
	expected := []string{"example.com/source/defs", "example.com/source/values"}
	if got := first.DependencyImports(""); !reflect.DeepEqual(got, expected) {
		t.Fatalf("first scope imports = %v, want %v", got, expected)
	}
	if got := second.DependencyImports(""); !reflect.DeepEqual(got, expected) {
		t.Fatalf("cached scope imports = %v, want %v", got, expected)
	}
	if len(compiler.DependencyImports("")) != 0 || len(compiler.SourceSnapshots()) != 0 {
		t.Fatal("usage state leaked into the parent compiler")
	}
	if !reflect.DeepEqual(first.SourceSnapshots(), second.SourceSnapshots()) {
		t.Fatal("cached schema lost its consulted source provenance")
	}
	foundGeneratedDefault := false
	for _, input := range second.Dependencies() {
		if filepath.Base(input.Path) == "values.gen.go" {
			foundGeneratedDefault = true
		}
		if input.PackagePath == "example.com/source/other" {
			t.Fatal("unrelated scope input leaked into cached schema provenance")
		}
	}
	if !foundGeneratedDefault {
		t.Fatal("cached default lost its generated declaration dependency")
	}
	detached := second.Dependencies()
	detached[0].Content[0] ^= 1
	if !reflect.DeepEqual(first.SourceSnapshots(), second.SourceSnapshots()) {
		t.Fatal("returned dependency bytes mutated shared cache state")
	}
}

func TestOnDemandSourceDoesNotRetainTransitiveImports(t *testing.T) {
	dir, _ := checkedSourceFixture(t)
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	first := compiler.Scope()
	parseCachedSchema(t, first, dir)
	second := compiler.Scope()
	parseCachedSchema(t, second, dir)
	expected := []string{"example.com/source/defs", "example.com/source/values"}
	for _, scope := range []*annotation.SourceCompiler{first, second} {
		if got := scope.DependencyImports(""); !reflect.DeepEqual(got, expected) {
			t.Fatalf("transitive source became a direct annotation import: %v", got)
		}
	}
	if !reflect.DeepEqual(first.SourceSnapshots(), second.SourceSnapshots()) {
		t.Fatal("cached schema lost on-demand source provenance")
	}
}

func TestSourceCompilerUsesCheckedImportNames(t *testing.T) {
	dir, loaded := checkedSourceFixture(t)
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir:      dir,
		Packages: loaded,
	})
	if err != nil {
		t.Fatal(err)
	}
	positions := token.NewFileSet()
	file, err := parser.ParseFile(positions, filepath.Join(dir, "imports.go"), `package app
import "context"
var _ context.Context
`, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", t.TempDir())
	if _, err := compiler.File(positions, file); err != nil {
		t.Fatalf("checked import metadata was reloaded: %v", err)
	}
	if len(compiler.DependencyImports("")) != 0 {
		t.Fatal("ordinary import became an annotation dependency")
	}
}

func TestSourceScopesHonorCancellationOnCacheHits(t *testing.T) {
	dir, loaded := checkedSourceFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	compiler, err := annotation.NewSourceCompiler(ctx, annotation.SourceOptions{
		Dir:      dir,
		Packages: loaded,
	})
	if err != nil {
		t.Fatal(err)
	}
	parseCachedSchema(t, compiler.Scope(), dir)
	scope := compiler.Scope()
	file, comments := parseSource(t, scope, dir, `package app
// +at:annotation:example.com/source/defs.Cached
type App struct{}
`)
	cancel()
	if _, err := file.Parse(comments, core.StructTarget); !errors.Is(err, context.Canceled) {
		t.Fatalf("cached parse ignored cancellation: %v", err)
	}
}

func TestSourceScopesPreserveFieldDeclarationUniverse(t *testing.T) {
	dir := sourceFixture(t)
	declaration, err := os.ReadFile("testdata/cache/field.go.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(dir, "dep", "field.gen.go"), string(declaration))
	schema, err := os.ReadFile("testdata/cache/field-schema.go.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"first", "second"} {
		writeTestFile(t, filepath.Join(dir, name, "schema.go"), string(schema))
	}
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Each root load creates a distinct go/types universe for their shared
	// dependency. Field positions must use their own universe's file set.
	for _, name := range []string{"first", "second"} {
		scope := compiler.Scope()
		source := "package app\n// +at:annotation:example.com/source/" + name + ".Schema\ntype App struct{}\n"
		file, comments := parseSource(t, scope, dir, source)
		if _, err := file.Parse(comments, core.StructTarget); err != nil {
			t.Fatal(err)
		}
		retained := false
		expected := filepath.Join(dir, "dep", "field.gen.go")
		for _, dependency := range scope.Dependencies() {
			if dependency.PackagePath != "example.com/source/dep" {
				continue
			}
			if dependency.Path != expected {
				t.Fatalf("%s mapped a field position into another file set: %s", name, dependency.Path)
			}
			retained = true
		}
		if !retained {
			t.Fatalf("%s lost the generated field declaration input", name)
		}
	}
}

func TestSourceCompilerSnapshotsCallerOverlay(t *testing.T) {
	dir := sourceFixture(t)
	path := filepath.Join(dir, "defs", "defs.go")
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	overlay := map[string][]byte{path: append([]byte(nil), original...)}
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir:     dir,
		Overlay: overlay,
	})
	if err != nil {
		t.Fatal(err)
	}
	overlay[path][0] = '!'
	overlay[path] = []byte("invalid caller mutation")
	file, group := parseSource(t, compiler.Scope(), dir, "package app\n// +at:annotation:example.com/source/defs.Audited:label=x\ntype Service struct{}")
	if _, err := file.Parse(group, core.StructTarget); err != nil {
		t.Fatalf("caller overlay mutated cache selection: %v", err)
	}
}
