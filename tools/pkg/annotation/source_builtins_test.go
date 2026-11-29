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

func TestBuiltinReferenceForms(t *testing.T) {
	dir := sourceFixture(t)
	builtin := core.Builtin{
		Namespace: "ioc",
		Definition: core.Identity{
			PackagePath: "example.com/source/defs",
			Name:        "Audited",
		},
	}
	for _, reference := range []string{
		"ioc:Audited",
		"ioc:review.Audited",
		"review.Audited",
		"ioc:example.com/source/defs.Audited",
		"example.com/source/defs.Audited",
	} {
		t.Run(reference, func(t *testing.T) {
			compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
				Dir:      dir,
				Builtins: []core.Builtin{builtin},
			})
			if err != nil {
				t.Fatal(err)
			}
			source := `package app
// +annotation:import:alias=review,path="example.com/source/defs"
// +at:` + reference + `:label=orders
type Service struct{}
`
			file, group := parseSource(t, compiler, dir, source)
			usages, err := file.Parse(group, core.StructTarget)
			if err != nil {
				t.Fatal(err)
			}
			if len(usages) != 1 || usages[0].Definition != (core.Identity{
				PackagePath: "example.com/source/defs",
				Name:        "Audited",
			}) {
				t.Fatalf("canonical usages = %#v", usages)
			}
			label, _ := usages[0].Attributes[0].Value.Scalar()
			if label != "orders" || !usages[0].Attributes[0].Present {
				t.Fatalf("attribute = %#v", usages[0].Attributes[0])
			}
		})
	}
}

func TestBuiltinAliasesCannotBypassDuplicates(t *testing.T) {
	dir := sourceFixture(t)
	for _, second := range []string{
		"review.Audited",
		"ioc:example.com/source/defs.Audited",
		"framework:Audited",
	} {
		t.Run(second, func(t *testing.T) {
			identity := core.Identity{
				PackagePath: "example.com/source/defs",
				Name:        "Audited",
			}
			compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
				Dir: dir,
				Builtins: []core.Builtin{
					{
						Namespace:  "ioc",
						Definition: identity,
					},
					{
						Namespace:  "framework",
						Definition: identity,
					},
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			file, group := parseSource(t, compiler, dir, `package app
// +annotation:import:alias=review,path="example.com/source/defs"
// +at:ioc:Audited:label=orders
// +at:`+second+`:label=other
type Service struct{}
`)
			if _, err := file.Parse(group, core.StructTarget); err == nil || !strings.Contains(err.Error(), "duplicate annotation") {
				t.Fatalf("duplicate canonical definition accepted: %v", err)
			}
		})
	}
}

func TestBuiltinBindingsRejectConflicts(t *testing.T) {
	for _, test := range []struct {
		name    string
		builtin core.Builtin
	}{
		{
			name: "standard binding conflict",
			builtin: core.Builtin{
				Namespace: "ioc",
				Definition: core.Identity{
					PackagePath: "example.com/other",
					Name:        "Bean",
				},
			},
		},
		{
			name: "invalid namespace",
			builtin: core.Builtin{
				Namespace: "bad:name",
				Definition: core.Identity{
					PackagePath: "example.com/defs",
					Name:        "Audited",
				},
			},
		},
		{
			name: "missing package",
			builtin: core.Builtin{
				Namespace: "framework",
				Definition: core.Identity{
					Name: "Audited",
				},
			},
		},
		{
			name: "invalid type name",
			builtin: core.Builtin{
				Namespace: "framework",
				Definition: core.Identity{
					PackagePath: "example.com/defs",
					Name:        "bad-name",
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
				Builtins: []core.Builtin{test.builtin},
			}); err == nil {
				t.Fatal("invalid or conflicting builtin accepted")
			}
		})
	}
}

func TestBuiltinRegistrationDoesNotLoadUnusedSchemas(t *testing.T) {
	dir := sourceFixture(t)
	var artifacts [][]byte
	for _, additional := range [][]core.Builtin{
		nil,
		{
			{
				Namespace: "unavailable",
				Definition: core.Identity{
					PackagePath: "example.invalid/unavailable",
					Name:        "Unused",
				},
			},
		},
	} {
		compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
			Dir:      dir,
			Builtins: additional,
		})
		if err != nil {
			t.Fatal(err)
		}
		file, group := parseSource(t, compiler, dir, `package app
// +at:ioc:Component
type Service struct{}
`)
		if _, err := file.Parse(group, core.StructTarget); err != nil {
			t.Fatal(err)
		}
		source, err := compiler.DependencySourceFor(annotation.DependencyOptions{
			PackageName: "app",
		})
		if err != nil {
			t.Fatal(err)
		}
		artifacts = append(artifacts, source)
	}
	if string(artifacts[0]) != string(artifacts[1]) {
		t.Fatal("unused catalog binding changed annotation dependency artifact")
	}
}

func TestBuiltinBindingOwnershipAndNoPackageFallback(t *testing.T) {
	dir := sourceFixture(t)
	additional := []core.Builtin{
		{
			Namespace: "ioc",
			Definition: core.Identity{
				PackagePath: "example.com/source/defs",
				Name:        "Audited",
			},
		},
		{
			Namespace: "ioc",
			Definition: core.Identity{
				PackagePath: "example.com/source/defs",
				Name:        "Audited",
			},
		},
	}
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir:      dir,
		Builtins: additional,
	})
	if err != nil {
		t.Fatal(err)
	}
	additional[0].Definition.PackagePath = "example.invalid/changed"
	file, group := parseSource(t, compiler, dir, `package app
// +at:ioc:Audited:label=orders
type Service struct{}
`)
	if _, err := file.Parse(group, core.StructTarget); err != nil {
		t.Fatal(err)
	}
	file, group = parseSource(t, compiler, dir, `package app
// +at:ioc:Label
type Service struct{}
`)
	if _, err := file.Parse(group, core.StructTarget); err == nil ||
		!strings.Contains(err.Error(), "unknown builtin annotation") ||
		!strings.Contains(err.Error(), "app.go:2:") {
		t.Fatalf("missing builtin lost diagnostic or fell back to scanning packages: %v", err)
	}
}

func TestExplicitReferencesDoNotRequireBuiltinRegistration(t *testing.T) {
	dir := sourceFixture(t)
	for _, reference := range []string{
		"framework:review.Audited",
		"framework:example.com/source/defs.Audited",
	} {
		t.Run(reference, func(t *testing.T) {
			compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
				Dir: dir,
			})
			if err != nil {
				t.Fatal(err)
			}
			source := `package app
// +annotation:import:alias=review,path="example.com/source/defs"
// +at:` + reference + `:label=orders
type Service struct{}
`
			file, group := parseSource(t, compiler, dir, source)
			usages, err := file.Parse(group, core.StructTarget)
			if err != nil {
				t.Fatal(err)
			}
			if len(usages) != 1 || usages[0].Definition.PackagePath != "example.com/source/defs" {
				t.Fatalf("explicit reference = %#v", usages)
			}
			source = strings.Replace(source, "type Service", "// +at:review.Audited:label=other\ntype Service", 1)
			file, group = parseSource(t, compiler, dir, source)
			if _, err := file.Parse(group, core.StructTarget); err == nil || !strings.Contains(err.Error(), "duplicate annotation") {
				t.Fatalf("explicit namespaces changed canonical duplicate rules: %v", err)
			}
		})
	}
}

func TestUnregisteredShorthandAndInvalidExplicitNamespaceRejected(t *testing.T) {
	dir := sourceFixture(t)
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, reference := range []string{
		"framework:Audited",
		"bad-namespace:review.Audited",
		"_:review.Audited",
	} {
		file, group := parseSource(t, compiler, dir, `package app
// +annotation:import:alias=review,path="example.com/source/defs"
// +at:`+reference+`:label=orders
type Service struct{}
`)
		if _, err := file.Parse(group, core.StructTarget); err == nil {
			t.Fatalf("accepted unresolved shorthand or invalid namespace %s", reference)
		}
	}
}
