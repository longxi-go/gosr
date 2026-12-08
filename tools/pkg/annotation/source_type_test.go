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
	"go/constant"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"testing"

	core "github.com/longxi-go/gosr/pkg/annotation"
	"github.com/longxi-go/gosr/tools/pkg/annotation"
)

func TestSourceTypeResolutionKeepsCallerUniverse(t *testing.T) {
	dir := sourceFixture(t)
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	file, _ := parseSource(t, compiler, dir, `package app
import ordinary "example.com/source/defs"
// +annotation:import:alias=audit,path="example.com/source/defs"
// ordinary and audit must refer to the same named Go type.
type Service struct{}`)
	dependency := types.NewPackage("example.com/source/defs", "defs")
	object := types.NewTypeName(token.NoPos, dependency, "Resource", nil)
	named := types.NewNamed(object, types.NewStruct(nil, nil), nil)
	dependency.Scope().Insert(object)
	app := types.NewPackage("example.com/source", "app")
	app.SetImports([]*types.Package{dependency})
	before := app.Scope().Len()
	for _, expression := range []string{"ordinary.Resource", "audit.Resource", "example.com/source/defs.Resource"} {
		resolved, err := file.ResolveType(context.Background(), annotation.TypeContext{
			Package:    app,
			Expression: expression,
		})
		if err != nil || resolved != named {
			t.Fatalf("%s resolved to %v, %v", expression, resolved, err)
		}
	}
	if app.Scope().Len() != before {
		t.Fatal("resolver mutated caller package scope")
	}
	resolved, err := file.ResolveType(context.Background(), annotation.TypeContext{
		Package:    app,
		Expression: "[]*audit.Resource",
	})
	if err != nil || resolved.(*types.Slice).Elem().(*types.Pointer).Elem() != named {
		t.Fatalf("composite = %v, %v", resolved, err)
	}
}

func TestSourceTypeReferencesValidateAndRetainSchemaDependencies(t *testing.T) {
	dir := sourceFixture(t)
	data, err := os.ReadFile("testdata/source/types.go.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "defs", "types.go"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	file, group := parseSource(t, compiler, dir, `package app
// +annotation:import:alias=audit,path="example.com/source/defs"
// +at:custom:audit.Related=audit.Resource
// +at:custom:audit.Related=[]*audit.Resource
type Service struct{}`)
	usages, err := file.Parse(group, core.MethodTarget)
	if err != nil || len(usages) != 2 {
		t.Fatalf("method repeatability = %#v, %v", usages, err)
	}
	ref, ok := usages[0].Attributes[0].Value.Reference()
	if !ok || ref.PackagePath != "example.com/source/defs" || ref.Name != "Resource" {
		t.Fatalf("reference = %#v", ref)
	}
	for _, expression := range []string{"audit.Missing", "unknown.Resource", "audit.init", "NoSuchType", "1+2"} {
		file, group = parseSource(t, compiler, dir, "package app\n// +annotation:import:alias=audit,path=\"example.com/source/defs\"\n// +at:custom:audit.Related="+expression+"\ntype Service struct{}")
		if _, err := file.Parse(group, core.FieldTarget); err == nil {
			t.Fatalf("invalid type reference accepted: %s", expression)
		}
	}
}

func TestSourceTypeReferencesAcceptCompositeTypes(t *testing.T) {
	dir := sourceFixture(t)
	data, err := os.ReadFile("testdata/source/types.go.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "defs", "types.go"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, expression := range []string{
		"func(input *audit.Resource) (result map[string][]*audit.Resource)",
		"[2]audit.Resource", "interface{Method(audit.Resource) error}", "struct{Value audit.Resource}",
	} {
		file, group := parseSource(t, compiler, dir, "package app\n// +annotation:import:alias=audit,path=\"example.com/source/defs\"\n// +at:custom:audit.Related="+expression+"\ntype Service struct{}")
		if _, err := file.Parse(group, core.FieldTarget); err != nil {
			t.Fatalf("%s: %v", expression, err)
		}
	}
}

func TestSourceGoImportNamesAndSiblingLocalTypes(t *testing.T) {
	dir := sourceFixture(t)
	data, err := os.ReadFile("testdata/source/types.go.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(dir, "defs", "types.go"), string(data))
	writeTestFile(t, filepath.Join(dir, "another", "types.go"), "package actual\ntype Visible struct{}\n")
	writeTestFile(t, filepath.Join(dir, "other.go"), "package app\ntype Sibling interface{ Read() string }\n")
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, expression := range []string{"actual.Visible", "Sibling"} {
		file, group := parseSource(t, compiler, dir, "package app\nimport \"example.com/source/another\"\n// +annotation:import:alias=audit,path=\"example.com/source/defs\"\n// +at:custom:audit.Related="+expression+"\ntype Service struct{}")
		if _, err := file.Parse(group, core.MethodTarget); err != nil {
			t.Fatalf("%s: %v", expression, err)
		}
	}
}

func TestSourceTypeResolutionReownsLexicalPackageNames(t *testing.T) {
	dir := sourceFixture(t)
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	file, _ := parseSource(t, compiler, dir, "package app\nimport contracts \"example.com/contracts\"\ntype Service struct{}")
	imported := types.NewPackage("example.com/contracts", "contracts")
	object := types.NewTypeName(token.NoPos, imported, "Repository", nil)
	named := types.NewNamed(object, types.NewInterfaceType(nil, nil).Complete(), nil)
	imported.Scope().Insert(object)
	pkg := types.NewPackage("example.com/source", "app")
	pkg.SetImports([]*types.Package{imported})
	lexical := types.NewScope(pkg.Scope(), 1, 100, "file")
	lexical.Insert(types.NewPkgName(2, pkg, "contracts", imported))
	resolved, err := file.ResolveType(context.Background(), annotation.TypeContext{
		Package:    pkg,
		Position:   10,
		Expression: "contracts.Repository",
	})
	if err != nil || resolved != named {
		t.Fatalf("lexical named type = %v, %v", resolved, err)
	}
}

func TestSourceForeignTypeReferencesAreSemanticallyChecked(t *testing.T) {
	dir := sourceFixture(t)
	data, err := os.ReadFile("testdata/source/types.go.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(dir, "defs", "types.go"), string(data))
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, expression := range []string{"[NotDeclared]int", "map[[]int]string", "[true]int", "audit.Resource[int]"} {
		file, group := parseSource(t, compiler, dir, "package app\n// +annotation:import:alias=audit,path=\"example.com/source/defs\"\n// +at:custom:audit.Related="+expression+"\ntype Service struct{}")
		if _, err := file.Parse(group, core.MethodTarget); err == nil {
			t.Fatalf("semantically invalid foreign type accepted: %s", expression)
		}
	}
}

func TestSourceDefaultTypesUseDefinitionScope(t *testing.T) {
	dir := sourceFixture(t)
	for _, name := range []string{"types", "default_types"} {
		data, err := os.ReadFile("testdata/source/" + name + ".go.tmpl")
		if err != nil {
			t.Fatal(err)
		}
		writeTestFile(t, filepath.Join(dir, "defs", name+".go"), string(data))
	}
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, definition := range []string{"DefaultTypes", "AdditionalDefault"} {
		file, group := parseSource(t, compiler, dir, "package app\n// +annotation:import:alias=audit,path=\"example.com/source/defs\"\n// +at:custom:audit."+definition+"\ntype Service struct{}")
		usages, err := file.Parse(group, core.StructTarget)
		if err != nil {
			t.Fatal(err)
		}
		for _, attribute := range usages[0].Attributes {
			if attribute.Origin == core.AbsentOrigin {
				continue
			}
			values := []core.Value{attribute.Value}
			if attribute.Value.Kind() == core.ListKind {
				values = attribute.Value.Items()
			}
			for _, value := range values {
				reference, _ := value.Reference()
				if _, err := file.ResolveType(context.Background(), annotation.TypeContext{
					Package:    types.NewPackage("example.com/source", "app"),
					Expression: reference.Expression,
				}); err != nil {
					t.Fatalf("default %s lost definition scope: %v", attribute.Name, err)
				}
			}
		}
	}
}

func TestSourceTypeReferencesUseLocalConstantsAndDotImports(t *testing.T) {
	dir := sourceFixture(t)
	data, err := os.ReadFile("testdata/source/types.go.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(dir, "defs", "types.go"), string(data))
	writeTestFile(t, filepath.Join(dir, "local.go"), "package app\nconst N = 3\n")
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, expression := range []string{"[N]int", "Resource"} {
		file, group := parseSource(t, compiler, dir, "package app\nimport . \"example.com/source/defs\"\n// +annotation:import:alias=audit,path=\"example.com/source/defs\"\n// +at:custom:audit.Related="+expression+"\ntype Service struct{}")
		if _, err := file.Parse(group, core.MethodTarget); err != nil {
			t.Fatalf("%s: %v", expression, err)
		}
	}
}

func TestSourceCanonicalReferencesPreserveQuotedTypeSyntax(t *testing.T) {
	dir := sourceFixture(t)
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	file, _ := parseSource(t, compiler, dir, "package app\ntype Service struct{}")
	pkg := types.NewPackage("example.com/source", "app")
	typ, err := file.ResolveType(context.Background(), annotation.TypeContext{
		Package:    pkg,
		Expression: "struct{ Value int `json:\"a/b.C\"` }",
	})
	if err != nil || typ.(*types.Struct).Tag(0) != "json:\"a/b.C\"" {
		t.Fatalf("struct tag rewritten: %v, %v", typ, err)
	}
	typ, err = file.ResolveType(context.Background(), annotation.TypeContext{
		Package:    pkg,
		Expression: `[len("a/b.C")]int`,
	})
	if err != nil || typ.(*types.Array).Len() != 5 {
		t.Fatalf("array constant rewritten: %v, %v", typ, err)
	}
}

func TestSourceCanonicalReferencesPreserveArrayConstantOperators(t *testing.T) {
	dir := sourceFixture(t)
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	file, _ := parseSource(t, compiler, dir, "package app\nimport other \"example.com/other\"\ntype Service struct{}")
	imported := types.NewPackage("example.com/other", "other")
	imported.Scope().Insert(types.NewConst(token.NoPos, imported, "Value", types.Typ[types.UntypedInt], constant.MakeInt64(3)))
	pkg := types.NewPackage("example.com/source", "app")
	pkg.Scope().Insert(types.NewConst(token.NoPos, pkg, "N", types.Typ[types.UntypedInt], constant.MakeInt64(12)))
	pkg.SetImports([]*types.Package{imported})
	typ, err := file.ResolveType(context.Background(), annotation.TypeContext{
		Package:    pkg,
		Expression: "[N/other.Value]int",
	})
	if err != nil || typ.(*types.Array).Len() != 4 {
		t.Fatalf("constant division rewritten: %v, %v", typ, err)
	}
}
