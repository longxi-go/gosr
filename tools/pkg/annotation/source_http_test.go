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

func TestStandardHTTPBuiltinSpellings(t *testing.T) {
	dir := sourceFixture(t)
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		short, canonical, attributes string
		target                       core.Target
	}{
		{
			"Controller",
			"Controller",
			":name=orders",
			core.StructTarget,
		},
		{
			"Request",
			"RequestMapping",
			":path=\"/api/v1/orders\"",
			core.StructTarget,
		},
		{
			"Get",
			"GetMapping",
			"=\"/:id\"",
			core.MethodTarget,
		},
		{
			"Post",
			"PostMapping",
			"=\"/\"",
			core.FunctionTarget,
		},
		{
			"Put",
			"PutMapping",
			"=\"/:id\"",
			core.MethodTarget,
		},
		{
			"Patch",
			"PatchMapping",
			"=\"/:id\"",
			core.MethodTarget,
		},
		{
			"Delete",
			"DeleteMapping",
			"=\"/:id\"",
			core.MethodTarget,
		},
		{
			"Head",
			"HeadMapping",
			"=\"/:id\"",
			core.MethodTarget,
		},
		{
			"Options",
			"OptionsMapping",
			"=\"/\"",
			core.MethodTarget,
		},
	} {
		for _, reference := range []string{"http:" + test.short, "http:" + test.canonical, "routes." + test.canonical, "http:routes." + test.canonical, "github.com/longxi-go/gosr/pkg/annotation/http." + test.canonical} {
			t.Run(reference, func(t *testing.T) {
				source := "package app\n// +annotation:import:alias=routes,path=\"github.com/longxi-go/gosr/pkg/annotation/http\"\n// +at:" + reference + test.attributes + "\ntype Endpoint struct{}\n"
				file, group := parseSource(t, compiler, dir, source)
				usages, err := file.Parse(group, test.target)
				if err != nil {
					t.Fatal(err)
				}
				if len(usages) != 1 || usages[0].Definition.Name != test.canonical || usages[0].Definition.PackagePath != "github.com/longxi-go/gosr/pkg/annotation/http" {
					t.Fatalf("HTTP spelling did not resolve canonically: %#v", usages)
				}
			})
		}
	}
}

func TestStandardHTTPAliasesRetainSchemaValidation(t *testing.T) {
	dir := sourceFixture(t)
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name, markers, diagnostic string
		target                    core.Target
	}{
		{
			"duplicate mapping",
			"// +at:http:Get=\"/one\"\n// +at:http:GetMapping=\"/two\"",
			"duplicate annotation",
			core.MethodTarget,
		},
		{
			"duplicate alias reference",
			"// +at:http:Request:path=\"/one\"\n// +at:routes.RequestMapping:path=\"/two\"",
			"duplicate annotation",
			core.StructTarget,
		},
		{
			"missing path",
			"// +at:http:Request",
			"required",
			core.StructTarget,
		},
		{
			"unknown attribute",
			"// +at:http:Request:path=\"/orders\",unknown=true",
			"unknown",
			core.StructTarget,
		},
		{
			"invalid target",
			"// +at:http:Get=\"/orders\"",
			"target",
			core.StructTarget,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := "package app\n// +annotation:import:alias=routes,path=\"github.com/longxi-go/gosr/pkg/annotation/http\"\n" + test.markers + "\ntype Endpoint struct{}\n"
			file, group := parseSource(t, compiler, dir, source)
			if _, err := file.Parse(group, test.target); err == nil || !strings.Contains(err.Error(), test.diagnostic) {
				t.Fatalf("HTTP alias lost %s validation: %v", test.diagnostic, err)
			}
		})
	}
}
