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

func TestAnnotationNamespaceContract(t *testing.T) {
	dir := sourceFixture(t)
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, reference, problem string
	}{
		{
			"custom alias",
			"custom:review.Audited",
			"",
		},
		{
			"custom full path",
			"custom:example.com/source/defs.Audited",
			"",
		},
		{
			"missing namespace",
			"review.Audited",
			"namespace is required",
		},
		{
			"missing namespace full path",
			"example.com/source/defs.Audited",
			"namespace is required",
		},
		{
			"unregistered namespace",
			"other:review.Audited",
			"unknown annotation namespace",
		},
		{
			"wrong framework namespace",
			"ioc:review.Audited",
			"not registered in namespace",
		},
		{
			"framework identity under custom",
			"custom:builtin.Bean",
			"cannot use the custom namespace",
		},
		{
			"wrong registered namespace",
			"http:builtin.Bean",
			"not registered in namespace",
		},
		{
			"missing current-package definition",
			"custom:Audited",
			"not found",
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			source := "package app\n// +annotation:import:alias=review,path=\"example.com/source/defs\"\n// +annotation:import:alias=builtin,path=\"github.com/longxi-go/gosr/pkg/annotation/ioc\"\n// +at:" + test.reference + ":label=orders\ntype Service struct{}"
			file, group := parseSource(t, compiler, dir, source)
			usages, err := file.Parse(group, core.StructTarget)
			if test.problem != "" {
				if err == nil || !strings.Contains(err.Error(), test.problem) {
					t.Fatalf("expected %q, got %v", test.problem, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(usages) != 1 || usages[0].Definition.PackagePath != "example.com/source/defs" {
				t.Fatalf("unexpected usages: %#v", usages)
			}
		})
	}
}

func TestCustomNamespaceCannotRegisterShorthand(t *testing.T) {
	_, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Builtins: []core.Builtin{
			{
				Namespace: "custom",
				Definition: core.Identity{
					PackagePath: "example.com/source/defs",
					Name:        "Audited",
				},
			},
		},
	})
	if err == nil || !strings.Contains(err.Error(), "reserved") {
		t.Fatalf("custom catalog must be rejected: %v", err)
	}
}
