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
	"testing"

	core "github.com/longxi-go/gosr/pkg/annotation"
	"github.com/longxi-go/gosr/tools/pkg/annotation"
)

func TestStandardAOPSchemasResolveAndPreserveExplicitOrder(t *testing.T) {
	dir := sourceFixture(t)
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		reference  string
		attributes string
		target     core.Target
		name       string
	}{
		{
			"aop:Aspect",
			":group=audit",
			core.StructTarget,
			"Aspect",
		},
		{
			"aop:Pointcut",
			"=\"execution(contracts.Orders.Get)\"",
			core.MethodTarget,
			"Pointcut",
		},
		{
			"aop:Around",
			":value=\"audited()\",order=0",
			core.MethodTarget,
			"Around",
		},
		{
			"aop:aspects.Around",
			"=\"audited()\"",
			core.MethodTarget,
			"Around",
		},
		{
			"aop:Proxy",
			":metadata=interface,enabled=true",
			core.FunctionTarget,
			"Proxy",
		},
	}
	for _, test := range cases {
		t.Run(test.reference, func(t *testing.T) {
			input := "package app\n// +annotation:import:alias=aspects,path=\"github.com/longxi-go/gosr/pkg/annotation/aop\"\n// +at:" + test.reference + test.attributes + "\ntype Endpoint struct{}\n"
			file, group := parseSource(t, compiler, dir, input)
			usages, err := file.Parse(group, test.target)
			if err != nil {
				t.Fatal(err)
			}
			if len(usages) != 1 || usages[0].Definition.Name != test.name || usages[0].Definition.PackagePath != "github.com/longxi-go/gosr/pkg/annotation/aop" {
				t.Fatalf("noncanonical AOP schema: %#v", usages)
			}
			if test.name == "Around" {
				found := false
				for _, attribute := range usages[0].Attributes {
					if attribute.Name == "order" {
						found = true
						if attribute.Present != (test.reference == "aop:Around") {
							t.Fatalf("omitted order conflated with explicit zero: %#v", attribute)
						}
					}
				}
				if !found {
					t.Fatal("order attribute omitted from schema")
				}
			}
		})
	}
}
