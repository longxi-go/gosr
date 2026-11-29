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
	"go/token"
	"testing"

	"github.com/longxi-go/gosr/pkg/annotation"
)

type DefinitionMutationFunc = func(*annotation.Definition)

func TestDefinitionRejectsAmbiguousSchemaPolicies(t *testing.T) {
	tests := []struct {
		name   string
		change DefinitionMutationFunc
	}{
		{
			"missing package",
			func(d *annotation.Definition) {
				d.Identity.PackagePath = ""
			},
		},
		{
			"noncanonical package",
			func(d *annotation.Definition) {
				d.Identity.PackagePath = "example.com/a/../defs"
			},
		},
		{
			"invalid name",
			func(d *annotation.Definition) {
				d.Identity.Name = "not-a-name"
			},
		},
		{
			"missing targets",
			func(d *annotation.Definition) {
				d.Targets = nil
			},
		},
		{
			"unknown target",
			func(d *annotation.Definition) {
				d.Targets = []annotation.Target{"ast-field"}
			},
		},
		{
			"duplicate target",
			func(d *annotation.Definition) {
				d.Targets = append(d.Targets, annotation.StructTarget)
			},
		},
		{
			"empty attribute name",
			func(d *annotation.Definition) {
				d.Attributes[0].Name = ""
			},
		},
		{
			"duplicate attribute",
			func(d *annotation.Definition) {
				d.Attributes = append(d.Attributes, d.Attributes[0])
			},
		},
		{
			"invalid attribute kind",
			func(d *annotation.Definition) {
				d.Attributes[0].Type.Kind = annotation.InvalidKind
			},
		},
		{
			"nested list",
			func(d *annotation.Definition) {
				d.Attributes[0].Type = annotation.AttributeType{
					Kind: annotation.ListKind,
					Element: &annotation.AttributeType{
						Kind: annotation.ListKind,
					},
				}
			},
		},
		{
			"list without element",
			func(d *annotation.Definition) {
				d.Attributes[0].Type = annotation.AttributeType{
					Kind: annotation.ListKind,
				}
			},
		},
		{
			"scalar with element",
			func(d *annotation.Definition) {
				d.Attributes[0].Type.Element = &annotation.AttributeType{
					Kind: annotation.StringKind,
				}
			},
		},
		{
			"mismatched list element",
			func(d *annotation.Definition) {
				d.Attributes[0].Type = annotation.AttributeType{
					Kind: annotation.ListKind,
					Element: &annotation.AttributeType{
						Kind: annotation.StringKind,
					},
				}
				value := annotation.List(annotation.String("ok"), annotation.Bool(false))
				d.Attributes[0].Default = &value
			},
		},
		{
			"invalid reference default",
			func(d *annotation.Definition) {
				d.Attributes[0].Type = annotation.AttributeType{
					Kind: annotation.TypeRefKind,
				}
				value := annotation.Reference(annotation.TypeRef{})
				d.Attributes[0].Default = &value
			},
		},
		{
			"mismatched default",
			func(d *annotation.Definition) {
				value := annotation.Bool(false)
				d.Attributes[0].Default = &value
			},
		},
		{
			"invalid default",
			func(d *annotation.Definition) {
				d.Attributes[0].Default = new(annotation.Value)
			},
		},
		{
			"incomplete named identity",
			func(d *annotation.Definition) {
				d.Attributes[0].Type.NamedType.Name = "Label"
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			definition := validDefinition()
			test.change(&definition)
			if err := definition.Validate(); err == nil {
				t.Fatal("invalid schema accepted")
			}
		})
	}
}

func TestDefinitionKeepsNamedScalarAndEmptyDefaults(t *testing.T) {
	definition := validDefinition()
	definition.Attributes[0].Type.NamedType = annotation.Identity{
		PackagePath: "example.com/defs",
		Name:        "Label",
	}
	if err := definition.Validate(); err != nil {
		t.Fatal(err)
	}
	list := annotation.List()
	definition.Attributes = append(definition.Attributes, annotation.Attribute{
		Name: "names",
		Type: annotation.AttributeType{
			Kind: annotation.ListKind,
			Element: &annotation.AttributeType{
				Kind: annotation.StringKind,
			},
		},
		Optional: true,
		Default:  &list,
	})
	if err := definition.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestUsageSeparatesSuppliedDefaultedAndAbsentValues(t *testing.T) {
	position := token.Position{
		Filename: "sample.go",
		Line:     12,
		Column:   4,
	}
	usage := annotation.Usage{
		Definition: annotation.Identity{
			PackagePath: "example.com/defs",
			Name:        "Settings",
		},
		Target:   annotation.StructTarget,
		Position: position,
		Attributes: []annotation.AttributeValue{
			{
				Name:     "explicit",
				Value:    annotation.Bool(false),
				Present:  true,
				Origin:   annotation.SuppliedOrigin,
				Position: position,
			},
			{
				Name:   "defaulted",
				Value:  annotation.Bool(false),
				Origin: annotation.DefaultOrigin,
			},
			{
				Name:   "absent",
				Origin: annotation.AbsentOrigin,
			},
		},
	}
	if !usage.Attributes[0].Present || usage.Attributes[1].Present || usage.Attributes[2].Value.Kind() != annotation.InvalidKind {
		t.Fatal("presence was collapsed into effective zero values")
	}
	if usage.Attributes[0].Origin == usage.Attributes[1].Origin || usage.Attributes[1].Origin == usage.Attributes[2].Origin {
		t.Fatal("origins were collapsed")
	}
	if usage.Position != position || usage.Attributes[0].Position != position {
		t.Fatal("usage/attribute source positions were lost")
	}
}

func validDefinition() annotation.Definition {
	value := annotation.String("")
	return annotation.Definition{
		Identity: annotation.Identity{
			PackagePath: "example.com/defs",
			Name:        "Settings",
		},
		Targets: []annotation.Target{annotation.StructTarget},
		Attributes: []annotation.Attribute{
			{
				Name: "prefix",
				Type: annotation.AttributeType{
					Kind: annotation.StringKind,
				},
				Optional: true,
				Default:  &value,
			},
		},
	}
}

func TestAttributeOmissionPolicies(t *testing.T) {
	defaultValue := annotation.Bool(false)
	tests := []struct {
		name      string
		attribute annotation.Attribute
		required  bool
	}{
		{
			"required by default",
			annotation.Attribute{},
			true,
		},
		{
			"optional retains absence",
			annotation.Attribute{
				Optional: true,
			},
			false,
		},
		{
			"default alone authorizes omission",
			annotation.Attribute{
				Default: &defaultValue,
			},
			false,
		},
		{
			"optional and default",
			annotation.Attribute{
				Optional: true,
				Default:  &defaultValue,
			},
			false,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.attribute.Required(); got != test.required {
				t.Fatalf("Required = %v, want %v", got, test.required)
			}
		})
	}
}

func TestDefinitionAcceptsAllSemanticTargetsAndCompositeReferenceDefault(t *testing.T) {
	reference := annotation.Reference(annotation.TypeRef{
		Expression: "map[string]*api.Service",
	})
	definition := annotation.Definition{
		Identity: annotation.Identity{
			PackagePath: "example.com/defs",
			Name:        "Expose",
		},
		Targets: []annotation.Target{
			annotation.StructTarget, annotation.InterfaceTarget, annotation.FunctionTarget,
			annotation.MethodTarget, annotation.FieldTarget,
		},
		Attributes: []annotation.Attribute{
			{
				Name: "value",
				Type: annotation.AttributeType{
					Kind: annotation.TypeRefKind,
				},
				Default: &reference,
			},
		},
	}
	if err := definition.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestTypeReferencePortableValidation(t *testing.T) {
	tests := []struct {
		name      string
		reference annotation.TypeRef
		valid     bool
	}{
		{
			"empty",
			annotation.TypeRef{},
			false,
		},
		{
			"whitespace",
			annotation.TypeRef{
				Expression: " ",
			},
			false,
		},
		{
			"composite",
			annotation.TypeRef{
				Expression: "[]*Service",
			},
			true,
		},
		{
			"canonical named",
			annotation.TypeRef{
				PackagePath: "example.com/api",
				Name:        "Service",
			},
			true,
		},
		{
			"incomplete named",
			annotation.TypeRef{
				Expression: "Service",
				Name:       "Service",
			},
			false,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.reference.Validate(); (err == nil) != test.valid {
				t.Fatalf("valid = %v, error = %v", test.valid, err)
			}
		})
	}
}
