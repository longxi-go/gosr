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
	"os"
	"path/filepath"
	"strings"
	"testing"

	core "github.com/longxi-go/gosr/pkg/annotation"
	"github.com/longxi-go/gosr/tools/pkg/annotation"
)

func TestSourceVendorSelection(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GOWORK", "off")
	writeTestFile(t, filepath.Join(dir, "go.mod"), "module example.com/app\n\ngo 1.27.0\nrequire example.com/schemas v1.0.0\n")
	writeTestFile(t, filepath.Join(dir, "vendor/modules.txt"), "# example.com/schemas v1.0.0\n## explicit; go 1.27.0\nexample.com/schemas\n")
	data, err := os.ReadFile("testdata/source/defs.go.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(dir, "vendor/example.com/schemas/defs.go"), string(data))
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	file, group := parseSource(t, compiler, dir, "package app\n// +annotation:import:alias=audit,path=\"example.com/schemas\"\n// +at:custom:audit.Audited:label=x\ntype Service struct{}")
	if _, err := file.Parse(group, core.StructTarget); err != nil {
		t.Fatal(err)
	}
	if err := compiler.VerifySources(compiler.SourceSnapshots()); err != nil {
		t.Fatalf("vendor source verification: %v", err)
	}
	if len(compiler.Dependencies()) != 1 || !strings.Contains(compiler.Dependencies()[0].Path, "vendor") {
		t.Fatalf("wrong vendor selection: %#v", compiler.Dependencies())
	}
}

func TestSourceDependencyInputsExcludeOwnedPackageAndRemainDetached(t *testing.T) {
	dir := sourceFixture(t)
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	file, group := parseSource(t, compiler, dir, "package app\n// +annotation:import:alias=audit,path=\"example.com/source/defs\"\n// +at:custom:audit.Audited:label=x\ntype Service struct{}")
	if _, err := file.Parse(group, core.StructTarget); err != nil {
		t.Fatal(err)
	}
	dependency := compiler.Dependencies()[0]
	if dependency.PackagePath != "example.com/source/defs" {
		t.Fatalf("identity = %q", dependency.PackagePath)
	}
	dependency.Content[0] = '!'
	if compiler.Dependencies()[0].Content[0] == '!' {
		t.Fatal("dependency snapshots leaked mutable bytes")
	}
	source, err := compiler.DependencySourceFor(annotation.DependencyOptions{
		PackageName: "defs",
		PackagePath: "example.com/source/defs",
	})
	if err != nil || strings.Contains(string(source), `"example.com/source/defs"`) || !strings.Contains(string(source), strings.TrimSuffix(annotation.DependencyGenerator.Header(), "\n")) {
		t.Fatalf("self import source = %s, %v", source, err)
	}
}

func TestSourceSamePackageBootstrapAndSchemaErrors(t *testing.T) {
	dir := sourceFixture(t)
	fixture, err := os.ReadFile("testdata/bootstrap/schema.go.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	source := string(fixture)
	path := filepath.Join(dir, "schemas.go")
	writeTestFile(t, path, source)
	writeTestFile(t, filepath.Join(dir, annotation.DependencyFileName), annotation.DependencyGenerator.Header()+"//go:build "+annotation.DependencyBuildTag+"\n\npackage app\n")
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	file, group := parseSource(t, compiler, dir, "package app\n// +annotation:import:alias=local,path=\"example.com/source\"\n// +at:custom:local.Audited:label=x\ntype Service struct{}")
	if _, err := file.Parse(group, core.StructTarget); err != nil {
		t.Fatal(err)
	}
	for _, dependency := range compiler.Dependencies() {
		if filepath.Base(dependency.Path) == annotation.DependencyFileName {
			t.Fatal("recursive generated dependency snapshot")
		}
	}
	source = strings.Replace(source, "Count Count", "Count MissingType", 1)
	writeTestFile(t, path, source)
	compiler, err = annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	file, group = parseSource(t, compiler, dir, "package app\n// +annotation:import:alias=local,path=\"example.com/source\"\n// +at:custom:local.Audited:label=x\ntype Service struct{}")
	if _, err := file.Parse(group, core.StructTarget); err == nil {
		t.Fatal("invalid schema hidden by bootstrap tolerance")
	}
}

func TestSourceOverlayWorkspaceAndTransitiveTypes(t *testing.T) {
	dir := sourceFixture(t)
	shared := filepath.Join(dir, "shared")
	writeTestFile(t, filepath.Join(shared, "go.mod"), "module example.com/shared\n\ngo 1.27.0\n")
	writeTestFile(t, filepath.Join(shared, "types.go"), "package shared\ntype Number int16\n")
	work := filepath.Join(dir, "go.work")
	writeTestFile(t, work, "go 1.27.0\nuse (\n .\n ./shared\n)\n")
	path := filepath.Join(dir, "defs", "defs.go")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	overlay := strings.Replace(string(content), "package defs", "package defs\nimport \"example.com/shared\"", 1)
	overlay = strings.Replace(overlay, "Count Count", "Count shared.Number", 1)
	overlay = strings.Replace(overlay, "default=false", "default=true", 1)
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir:     dir,
		Env:     append(os.Environ(), "GOWORK="+work),
		Overlay: map[string][]byte{path: []byte(overlay)},
	})
	if err != nil {
		t.Fatal(err)
	}
	file, group := parseSource(t, compiler, dir, "package app\n// +annotation:import:alias=audit,path=\"example.com/source/defs\"\n// +at:custom:audit.Audited:label=x\ntype Service struct{}")
	usages, err := file.Parse(group, core.StructTarget)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := usages[0].Attributes[4].Value.Scalar()
	if got != "true" {
		t.Fatalf("overlay ignored, default = %s", got)
	}
	var found bool
	for _, dependency := range compiler.Dependencies() {
		if dependency.Path == path && string(dependency.Content) != overlay {
			t.Fatal("snapshot ignored overlay")
		}
		if dependency.PackagePath == "example.com/shared" {
			found = true
		}
	}
	if !found {
		t.Fatal("transitive named scalar source dependency missing")
	}
	if err := compiler.VerifySources(compiler.SourceSnapshots()); err != nil {
		t.Fatalf("workspace overlay verification: %v", err)
	}
	after, err := os.ReadFile(path)
	if err != nil || string(after) != string(content) {
		t.Fatal("read-only loader wrote overlay to source")
	}
}

func TestSourceReadonlyOverridesMutatingGoFlags(t *testing.T) {
	dir := sourceFixture(t)
	schemas := filepath.Join(dir, "external")
	data, err := os.ReadFile("testdata/source/defs.go.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(schemas, "go.mod"), "module example.com/schemas\n\ngo 1.27.0\n")
	writeTestFile(t, filepath.Join(schemas, "schema.go"), string(data))
	module := filepath.Join(dir, "go.mod")
	before, err := os.ReadFile(module)
	if err != nil {
		t.Fatal(err)
	}
	original := string(before) + "\nreplace example.com/schemas => ./external\n"
	writeTestFile(t, module, original)
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
		Env: append(os.Environ(), "GOFLAGS=-mod=mod"),
	})
	if err != nil {
		t.Fatal(err)
	}
	file, group := parseSource(t, compiler, dir, "package app\n// +annotation:import:alias=audit,path=\"example.com/schemas\"\n// +at:custom:audit.Audited:label=x\ntype Service struct{}")
	_, _ = file.Parse(group, core.StructTarget)
	if err := compiler.VerifySources([]annotation.SourceSnapshot{
		{
			PackagePath: "example.com/schemas",
			Sources:     map[string]string{"schema.go": "missing"},
		},
	}); err == nil {
		t.Fatal("readonly verification accepted missing requirement")
	}
	after, err := os.ReadFile(module)
	if err != nil || string(after) != original {
		t.Fatal("schema discovery mutated go.mod")
	}
}

func TestSourceDependencyIncludesAliasDeclaration(t *testing.T) {
	dir := sourceFixture(t)
	writeTestFile(t, filepath.Join(dir, "base", "base.go"), "package base\ntype Number int16\n")
	writeTestFile(t, filepath.Join(dir, "bridge", "zz_types.gen.go"), "// Code generated by declaration generator. DO NOT EDIT.\npackage bridge\nimport \"example.com/source/base\"\ntype Number = base.Number\n")
	path := filepath.Join(dir, "defs", "defs.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	source := strings.Replace(string(data), "package defs", "package defs\nimport \"example.com/source/bridge\"", 1)
	source = strings.Replace(source, "Count Count", "Count bridge.Number", 1)
	writeTestFile(t, path, source)
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	file, group := parseSource(t, compiler, dir, "package app\n// +annotation:import:alias=audit,path=\"example.com/source/defs\"\n// +at:custom:audit.Audited:label=x\ntype Service struct{}")
	if _, err := file.Parse(group, core.StructTarget); err != nil {
		t.Fatal(err)
	}
	seen := make(map[string]bool)
	for _, dependency := range compiler.Dependencies() {
		seen[dependency.PackagePath] = true
	}
	if !seen["example.com/source/bridge"] || !seen["example.com/source/base"] {
		t.Fatalf("alias dependency chain incomplete: %v", seen)
	}
}
