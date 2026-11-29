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

func TestBuiltinSpellingAliasesShareIdentityAndOwnership(t *testing.T) {
	dir := sourceFixture(t)
	aliases := []string{"Audit"}
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
		Builtins: []core.Builtin{
			{
				Namespace: "framework",
				Definition: core.Identity{
					PackagePath: "example.com/source/defs",
					Name:        "Audited",
				},
				Aliases: aliases,
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	aliases[0] = "Changed"
	for _, reference := range []string{"framework:Audit", "framework:Audited"} {
		file, group := parseSource(t, compiler, dir, "package app\n// +at:"+reference+":label=orders\ntype Service struct{}\n")
		usages, err := file.Parse(group, core.StructTarget)
		if err != nil {
			t.Fatal(err)
		}
		if len(usages) != 1 || usages[0].Definition.Name != "Audited" || usages[0].Definition.PackagePath != "example.com/source/defs" {
			t.Fatalf("alias changed identity: %#v", usages)
		}
	}
	file, group := parseSource(t, compiler, dir, "package app\n// +at:framework:Changed\ntype Service struct{}\n")
	if _, err := file.Parse(group, core.StructTarget); err == nil {
		t.Fatal("caller mutation changed registered aliases")
	}
	file, group = parseSource(t, compiler, dir, "package app\n// +at:framework:Audit:label=one\n// +at:framework:Audited:label=two\ntype Service struct{}\n")
	if _, err := file.Parse(group, core.StructTarget); err == nil || !strings.Contains(err.Error(), "duplicate annotation") {
		t.Fatalf("alias bypassed duplicate validation: %v", err)
	}
}

func TestBuiltinSpellingAliasesRejectInvalidNamesAndConflicts(t *testing.T) {
	for _, name := range []string{"", "_", "bad-name", "for", "web.Audit", "Bean"} {
		t.Run(name, func(t *testing.T) {
			_, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
				Builtins: []core.Builtin{
					{
						Namespace: "ioc",
						Definition: core.Identity{
							PackagePath: "example.invalid/defs",
							Name:        "Custom",
						},
						Aliases: []string{name},
					},
				},
			})
			if err == nil {
				t.Fatalf("invalid/conflicting builtin alias %q accepted", name)
			}
		})
	}
	for _, reverse := range []bool{false, true} {
		bindings := []core.Builtin{
			{
				Namespace: "framework",
				Definition: core.Identity{
					PackagePath: "example.invalid/first",
					Name:        "First",
				},
				Aliases: []string{"Shared"},
			},
			{
				Namespace: "framework",
				Definition: core.Identity{
					PackagePath: "example.invalid/second",
					Name:        "Shared",
				},
			},
		}
		if reverse {
			bindings[0], bindings[1] = bindings[1], bindings[0]
		}
		if _, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
			Builtins: bindings,
		}); err == nil {
			t.Fatal("registration order hid an alias/canonical name conflict")
		}
	}
}

func TestBuiltinSpellingAliasesRemainLazyAndIdempotent(t *testing.T) {
	dir := sourceFixture(t)
	builtin := core.Builtin{
		Namespace: "missing",
		Definition: core.Identity{
			PackagePath: "example.invalid/unavailable",
			Name:        "Unavailable",
		},
		Aliases: []string{"Absent", "Unavailable", "Absent"},
	}
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir:      dir,
		Builtins: []core.Builtin{builtin, builtin},
	})
	if err != nil {
		t.Fatal(err)
	}
	file, group := parseSource(t, compiler, dir, "package app\n// +at:ioc:Component\ntype Service struct{}\n")
	if _, err := file.Parse(group, core.StructTarget); err != nil {
		t.Fatal(err)
	}
	data, err := compiler.DependencySourceFor(annotation.DependencyOptions{
		PackageName: "app",
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "example.invalid/unavailable") || strings.Contains(string(data), "gosr/pkg/annotation/http") {
		t.Fatalf("unused bindings created schema dependencies: %s", data)
	}
}
