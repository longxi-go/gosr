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

package ioc_test

import (
	"reflect"
	"testing"

	"github.com/longxi-go/gosr/pkg/annotation"
	"github.com/longxi-go/gosr/pkg/annotation/ioc"
	contracts "github.com/longxi-go/gosr/pkg/ioc"
)

func TestPortableSchemasRetainTypeIntent(t *testing.T) {
	schemas := []struct {
		schema reflect.Type
		field  string
		want   reflect.Type
	}{
		{
			reflect.TypeFor[ioc.Expose](),
			"Value",
			reflect.TypeFor[annotation.TypeRef](),
		},
		{
			reflect.TypeFor[ioc.ConditionalOnBean](),
			"Type",
			reflect.TypeFor[annotation.TypeRef](),
		},
		{
			reflect.TypeFor[ioc.ConditionalOnMissingBean](),
			"Type",
			reflect.TypeFor[annotation.TypeRef](),
		},
		{
			reflect.TypeFor[ioc.Scope](),
			"Value",
			reflect.TypeFor[contracts.ScopeID](),
		},
		{
			reflect.TypeFor[ioc.ConditionalOnProperty](),
			"HavingValue",
			reflect.TypeFor[string](),
		},
	}
	for _, test := range schemas {
		field, ok := test.schema.FieldByName(test.field)
		if !ok || field.Type != test.want {
			t.Fatalf("%s.%s lost its semantic field type", test.schema.Name(), test.field)
		}
	}
}

func TestPortableSchemaCapabilityInventory(t *testing.T) {
	schemas := []reflect.Type{
		reflect.TypeFor[ioc.Bean](), reflect.TypeFor[ioc.Component](),
		reflect.TypeFor[ioc.Inject](), reflect.TypeFor[ioc.Param](),
		reflect.TypeFor[ioc.Scope](), reflect.TypeFor[ioc.Qualifier](),
		reflect.TypeFor[ioc.Expose](), reflect.TypeFor[ioc.Primary](),
		reflect.TypeFor[ioc.Lazy](), reflect.TypeFor[ioc.DependsOn](),
		reflect.TypeFor[ioc.Order](), reflect.TypeFor[ioc.Profile](),
		reflect.TypeFor[ioc.ConditionalOnBean](), reflect.TypeFor[ioc.ConditionalOnMissingBean](),
		reflect.TypeFor[ioc.ConditionalOnProperty](), reflect.TypeFor[ioc.Listener](),
		reflect.TypeFor[ioc.Listen](),
	}
	for _, schema := range schemas {
		if schema.Kind() != reflect.Struct || schema.Name() == "" {
			t.Fatalf("%v must be a named struct schema", schema)
		}
	}
}
