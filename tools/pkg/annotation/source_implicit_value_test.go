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

func TestImplicitValuePresenceAndShorthand(t *testing.T) {
	dir := sourceFixture(t)
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, attributes, value string
		present                 bool
	}{
		{
			"omitted",
			":label=orders",
			"",
			false,
		},
		{
			"explicit empty",
			":label=orders,value=\"\"",
			"",
			true,
		},
		{
			"explicit value",
			":label=orders,value=\"admin\"",
			"admin",
			true,
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			source := "package app\n// +annotation:import:alias=review,path=\"example.com/source/defs\"\n// +at:custom:review.Audited" + test.attributes + "\ntype Service struct{}"
			file, group := parseSource(t, compiler, dir, source)
			usages, err := file.Parse(group, core.StructTarget)
			if err != nil {
				t.Fatal(err)
			}
			var found bool
			for _, attribute := range usages[0].Attributes {
				if attribute.Name != core.ValueAttribute {
					continue
				}
				found = true
				value, available := attribute.Value.Scalar()
				if attribute.Present != test.present || value != test.value || available != test.present {
					t.Fatalf("implicit value: %#v", attribute)
				}
				if test.present && (attribute.Origin != core.SuppliedOrigin || !attribute.Position.IsValid()) {
					t.Fatalf("lost supplied provenance: %#v", attribute)
				}
				if !test.present && (attribute.Origin != core.AbsentOrigin || attribute.Position.IsValid()) {
					t.Fatalf("absent became a default: %#v", attribute)
				}
			}
			if !found {
				t.Fatal("missing implicit value metadata")
			}
		})
	}
	definition, err := compiler.Definition(core.Identity{
		PackagePath: "example.com/source/defs",
		Name:        "Audited",
	})
	if err != nil {
		t.Fatal(err)
	}
	value := definition.Attributes[len(definition.Attributes)-1]
	if value.Name != core.ValueAttribute || value.Type.Kind != core.StringKind || !value.Optional || value.Default != nil {
		t.Fatalf("implicit schema: %#v", value)
	}
}

func TestMaterializeImplicitValue(t *testing.T) {
	dir, source := materializationFixture(t)
	source = strings.Replace(source, ":enabled=false", ":value=\"admin\",enabled=false", 1)
	query, err := os.ReadFile("testdata/materialization/implicit_query_test.go.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(dir, "implicit_test.go"), string(query))
	verifyMaterializedProgram(t, dir, source, "")
}

func TestExplicitValueRetainsTypeAndRequiredness(t *testing.T) {
	dir := sourceFixture(t)
	path := filepath.Join(dir, "defs", "defs.go")
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, path, strings.Replace(string(source), "name=count,optional=true", "name=value", 1))
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	definition, err := compiler.Definition(core.Identity{
		PackagePath: "example.com/source/defs",
		Name:        "Audited",
	})
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, attribute := range definition.Attributes {
		if attribute.Name == core.ValueAttribute {
			count++
			if attribute.Type.Kind != core.IntegerKind || !attribute.Required() {
				t.Fatalf("explicit declaration overwritten: %#v", attribute)
			}
		}
	}
	if count != 1 {
		t.Fatalf("expected one value attribute, got %d", count)
	}
	for _, test := range []struct {
		attributes, problem string
	}{
		{
			":label=orders,value=-128",
			"",
		},
		{
			":label=orders,value=128",
			"overflows",
		},
		{
			":label=orders",
			"missing required attribute value",
		},
		{
			":label=orders,value=-1,value=1",
			"duplicate attribute",
		},
	} {
		file, group := parseSource(t, compiler, dir, "package app\n// +annotation:import:alias=audit,path=\"example.com/source/defs\"\n// +at:custom:audit.Audited"+test.attributes+"\ntype Service struct{}")
		_, err := file.Parse(group, core.StructTarget)
		if test.problem == "" {
			if err != nil {
				t.Fatal(err)
			}
		} else if err == nil || !strings.Contains(err.Error(), test.problem) {
			t.Fatalf("expected %q, got %v", test.problem, err)
		}
	}
}

func TestImplicitValueShorthandMatchesNamedAttribute(t *testing.T) {
	dir, _ := materializationFixture(t)
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, literal := range []string{`"admin"`, `""`, `"false"`} {
		var values []core.AttributeValue
		for _, arguments := range []string{"=" + literal, ":value=" + literal} {
			source := "package app\n// +annotation:import:path=\"example.com/source/defs\"\n// +at:custom:schemas.Audited" + arguments + "\ntype Service struct{}"
			file, group := parseSource(t, compiler, dir, source)
			usages, err := file.Parse(group, core.StructTarget)
			if err != nil {
				t.Fatal(err)
			}
			for _, attribute := range usages[0].Attributes {
				if attribute.Name == core.ValueAttribute {
					values = append(values, attribute)
				}
			}
		}
		if len(values) != 2 {
			t.Fatalf("expected two value records, got %#v", values)
		}
		first, _ := values[0].Value.Scalar()
		second, _ := values[1].Value.Scalar()
		if first != second || values[0].Value.Kind() != core.StringKind || values[1].Value.Kind() != core.StringKind ||
			!values[0].Present || !values[1].Present || values[0].Origin != core.SuppliedOrigin || values[1].Origin != core.SuppliedOrigin {
			t.Fatalf("shorthand differs from named value: %#v", values)
		}
	}
}

func TestBootstrapAnnotationsAcceptImplicitStringMetadata(t *testing.T) {
	dir := sourceFixture(t)
	path := filepath.Join(dir, "defs", "defs.go")
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	source = []byte(strings.ReplaceAll(string(source), "+at:annotation:Definition", `+at:annotation:Definition="definition-label"`))
	source = []byte(strings.ReplaceAll(string(source), "+at:annotation:Attribute:name=", `+at:annotation:Attribute:value="attribute-label",name=`))
	writeTestFile(t, path, string(source))
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	definition, err := compiler.Definition(core.Identity{
		PackagePath: "example.com/source/defs",
		Name:        "Audited",
	})
	if err != nil {
		t.Fatal(err)
	}
	if definition.Attributes[0].Name != "label" || definition.Repeatable {
		t.Fatalf("metadata changed declaration semantics: %#v", definition)
	}
}
