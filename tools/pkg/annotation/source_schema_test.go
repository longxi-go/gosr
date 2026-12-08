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
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	core "github.com/longxi-go/gosr/pkg/annotation"
	"github.com/longxi-go/gosr/tools/pkg/annotation"
)

func TestSourceSchemaPresenceAndNoExecution(t *testing.T) {
	dir := sourceFixture(t)
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	file, decl := parseSource(t, compiler, dir, `package app
// +annotation:import:alias=audit,path="example.com/source/defs"
// +at:custom:audit.Audited:label="",enabled=false,count=0,names={}
type Service struct{}`)
	usages, err := file.Parse(decl, core.StructTarget)
	if err != nil {
		t.Fatal(err)
	}
	if len(usages) != 1 || usages[0].Definition.PackagePath != "example.com/source/defs" {
		t.Fatalf("usages = %#v", usages)
	}
	attrs := usages[0].Attributes
	want := []struct {
		name    string
		present bool
		origin  core.Origin
		scalar  string
	}{
		{
			"label",
			true,
			core.SuppliedOrigin,
			"",
		},
		{
			"enabled",
			true,
			core.SuppliedOrigin,
			"false",
		},
		{
			"count",
			true,
			core.SuppliedOrigin,
			"0",
		},
		{
			"names",
			true,
			core.SuppliedOrigin,
			"",
		},
		{
			"fallback",
			false,
			core.DefaultOrigin,
			"false",
		},
		{
			"missing",
			false,
			core.AbsentOrigin,
			"",
		},
	}
	for i, w := range want {
		scalar, _ := attrs[i].Value.Scalar()
		if attrs[i].Name != w.name || attrs[i].Present != w.present || attrs[i].Origin != w.origin || scalar != w.scalar {
			t.Fatalf("attribute %d = %#v (%s)", i, attrs[i], scalar)
		}
	}
	if len(compiler.Dependencies()) == 0 {
		t.Fatal("schema dependencies missing")
	}
	input, err := compiler.DependencySource("app")
	if err != nil || !strings.Contains(string(input), `"example.com/source/defs"`) || !strings.Contains(string(input), "//go:build annotation_dependencies") {
		t.Fatalf("dependency input = %s, %v", input, err)
	}
}

func TestSourceSchemaDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		name, annotations, message string
		target                     core.Target
	}{
		{
			"unknown attribute",
			"+at:custom:audit.Audited:label=x,wat=1",
			"unknown attribute",
			core.StructTarget,
		},
		{
			"required",
			"+at:custom:audit.Audited",
			"required attribute",
			core.StructTarget,
		},
		{
			"repeated attribute",
			"+at:custom:audit.Audited:label=x,label=y",
			"duplicate attribute",
			core.StructTarget,
		},
		{
			"boolean",
			"+at:custom:audit.Audited:label=x,enabled=1",
			"boolean",
			core.StructTarget,
		},
		{
			"target",
			"+at:custom:audit.Audited:label=x",
			"target",
			core.FieldTarget,
		},
		{
			"unknown definition",
			"+at:custom:audit.Missing",
			"Missing",
			core.StructTarget,
		},
		{
			"canonical duplicate",
			"+at:custom:audit.Audited:label=x\n// +at:custom:example.com/source/defs.Audited:label=y",
			"duplicate annotation",
			core.StructTarget,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := sourceFixture(t)
			compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
				Dir: dir,
			})
			if err != nil {
				t.Fatal(err)
			}
			file, group := parseSource(t, compiler, dir, "package app\n// +annotation:import:alias=audit,path=\"example.com/source/defs\"\n// "+tc.annotations+"\ntype Service struct{}")
			_, err = file.Parse(group, tc.target)
			if err == nil || !strings.Contains(err.Error(), tc.message) || !strings.Contains(err.Error(), "app.go:") {
				t.Fatalf("error = %v, want %s with position", err, tc.message)
			}
		})
	}
}

func TestSourceBuiltinForeignDomainsAndRemovedSyntax(t *testing.T) {
	dir := sourceFixture(t)
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir:              dir,
		RejectedPrefixes: []string{"+nemo:", "+ioc:"},
	})
	if err != nil {
		t.Fatal(err)
	}
	file, group := parseSource(t, compiler, dir, `package app
// +at:ioc:Component
// +at:props:ConfigurationProperties:prefix=""
type Configuration struct{}`)
	usages, err := file.Parse(group, core.StructTarget)
	if err != nil || len(usages) != 2 {
		t.Fatalf("coexisting usages = %#v, %v", usages, err)
	}
	for _, raw := range []string{"+nemo:config:prefix=x", "+ioc:component"} {
		file, group = parseSource(t, compiler, dir, "package app\n// "+raw+"\ntype Configuration struct{}")
		if _, err := file.Parse(group, core.StructTarget); err == nil || !strings.Contains(err.Error(), "unsupported annotation syntax") {
			t.Fatalf("legacy syntax error = %v", err)
		}
	}
}

func TestSourceSchemaRejectsInvalidDefinitions(t *testing.T) {
	for _, test := range []struct {
		name, from, to, message string
	}{
		{
			"unmarked",
			"// +at:annotation:Definition",
			"",
			"not an annotation Definition",
		},
		{
			"generic",
			"type Audited struct",
			"type Audited[T any] struct",
			"non-generic",
		},
		{
			"wrong target",
			"Target={struct}",
			"Target={ast-field}",
			"target",
		},
		{
			"scalar target list",
			"Target={struct}",
			"Target=struct",
			"list",
		},
		{
			"nested list",
			"Names []Label",
			"Names [][]Label",
			"nested lists",
		},
		{
			"default kind",
			"default=false",
			"default=wrong",
			"invalid default",
		},
		{
			"missing attribute name",
			"Attribute:name=label",
			"Attribute:optional=true",
			"explicit name",
		},
		{
			"invalid metadata",
			"Attribute:name=label",
			"Attribute:name=label,unknown=true",
			"unknown Attribute",
		},
		{
			"unexported",
			"Label Label",
			"label Label",
			"exported fields",
		},
		{
			"fake TypeRef",
			"Names []Label",
			"Names TypeRef",
			"unsupported schema attribute",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := sourceFixture(t)
			path := filepath.Join(dir, "defs", "defs.go")
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			source := strings.Replace(string(data), test.from, test.to, 1) + "\ntype TypeRef struct{}\n"
			if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
				t.Fatal(err)
			}
			compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
				Dir: dir,
			})
			if err != nil {
				t.Fatal(err)
			}
			file, group := parseSource(t, compiler, dir, "package app\n// +annotation:import:alias=audit,path=\"example.com/source/defs\"\n// +at:custom:audit.Audited:label=x\ntype Service struct{}")
			if _, err := file.Parse(group, core.StructTarget); err == nil || !strings.Contains(err.Error(), test.message) {
				t.Fatalf("error = %v, want %s", err, test.message)
			}
		})
	}
}

func TestSourceSchemaNumericBounds(t *testing.T) {
	dir := sourceFixture(t)
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	file, group := parseSource(t, compiler, dir, "package app\n// +annotation:import:alias=audit,path=\"example.com/source/defs\"\n// +at:custom:audit.Audited:label=x,count=128\ntype Service struct{}")
	if _, err := file.Parse(group, core.StructTarget); err == nil || !strings.Contains(err.Error(), "overflows") {
		t.Fatalf("overflow error = %v", err)
	}
}

func TestSourceAliasesAreFileLocalAndExplicit(t *testing.T) {
	dir := sourceFixture(t)
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, imports := range []string{
		"// +annotation:import:alias=audit,path=\"example.com/source/defs\"\n// +annotation:import:alias=audit,path=\"example.com/source/other\"",
		"import audit \"fmt\"\n// +annotation:import:alias=audit,path=\"example.com/source/defs\"",
	} {
		fs := token.NewFileSet()
		input, err := parser.ParseFile(fs, filepath.Join(dir, "app.go"), "package app\n"+imports+"\ntype Service struct{}", parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := compiler.File(fs, input); err == nil {
			t.Fatal("conflicting alias accepted")
		}
	}
	file, group := parseSource(t, compiler, dir, "package app\n// +at:ioc:audit.Bean\ntype Service struct{}")
	if _, err := file.Parse(group, core.StructTarget); err == nil || !strings.Contains(err.Error(), "unresolved annotation alias") {
		t.Fatalf("explicit failed ref fell back to builtin: %v", err)
	}
}

func TestSourceCompilerDoesNotCheckIncompleteApplication(t *testing.T) {
	dir := sourceFixture(t)
	// A generated method and an ordinary Go symbol are absent on first generation.
	if err := os.WriteFile(filepath.Join(dir, "app.go"), []byte("package app\nvar _ = missingGeneratedSymbol\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	file, group := parseSource(t, compiler, dir, "package app\n// +at:props:ConfigurationProperties:prefix=\"\"\ntype Configuration struct{}")
	if _, err := file.Parse(group, core.StructTarget); err != nil {
		t.Fatal(err)
	}
	if _, err := file.Parse(group, core.Target("")); err == nil {
		t.Fatal("orphan annotation accepted")
	}
}

func TestSourceAllPortableSchemas(t *testing.T) {
	dir := sourceFixture(t)
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		raw    string
		target core.Target
	}{
		{
			"+at:ioc:Bean",
			core.FunctionTarget,
		},
		{
			"+at:ioc:Component",
			core.StructTarget,
		},
		{
			"+at:ioc:Scope=singleton",
			core.StructTarget,
		},
		{
			"+at:ioc:Qualifier=test",
			core.StructTarget,
		},
		{
			"+at:ioc:Expose=error",
			core.StructTarget,
		},
		{
			"+at:ioc:Primary",
			core.StructTarget,
		},
		{
			"+at:ioc:Lazy",
			core.StructTarget,
		},
		{
			"+at:ioc:DependsOn=other",
			core.StructTarget,
		},
		{
			"+at:ioc:Order=0",
			core.MethodTarget,
		},
		{
			"+at:ioc:Inject",
			core.FieldTarget,
		},
		{
			"+at:ioc:Param:parameter=arg",
			core.FunctionTarget,
		},
		{
			"+at:ioc:Listener",
			core.StructTarget,
		},
		{
			"+at:ioc:Listen",
			core.MethodTarget,
		},
		{
			"+at:ioc:ConditionalOnBean:type=error",
			core.StructTarget,
		},
		{
			"+at:ioc:ConditionalOnMissingBean:type=error",
			core.StructTarget,
		},
		{
			"+at:ioc:ConditionalOnProperty:name={key}",
			core.StructTarget,
		},
		{
			"+at:ioc:Profile={dev}",
			core.StructTarget,
		},
		{
			"+at:props:ConfigurationProperties:prefix=\"\"",
			core.StructTarget,
		},
		{
			"+at:annotation:Definition",
			core.StructTarget,
		},
		{
			"+at:annotation:Target={struct}",
			core.StructTarget,
		},
		{
			"+at:annotation:Repeatable",
			core.StructTarget,
		},
		{
			"+at:annotation:Attribute:name=value",
			core.FieldTarget,
		},
	} {
		file, group := parseSource(t, compiler, dir, "package app\n// "+test.raw+"\ntype Service struct{}")
		if _, err := file.Parse(group, test.target); err != nil {
			t.Fatalf("%s: %v", test.raw, err)
		}
	}
}

func TestSourceIntegerUsesSelectedArchitecture(t *testing.T) {
	dir := sourceFixture(t)
	path := filepath.Join(dir, "defs", "defs.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, path, strings.Replace(string(data), "type Count int8", "type Count int", 1))
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
		Env: append(os.Environ(), "GOOS=linux", "GOARCH=386", "CGO_ENABLED=0"),
	})
	if err != nil {
		t.Fatal(err)
	}
	file, group := parseSource(t, compiler, dir, "package app\n// +annotation:import:alias=audit,path=\"example.com/source/defs\"\n// +at:custom:audit.Audited:label=x,count=2147483648\ntype Service struct{}")
	if _, err := file.Parse(group, core.StructTarget); err == nil || !strings.Contains(err.Error(), "overflows") {
		t.Fatalf("32-bit int bounds not checked: %v", err)
	}
}
