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

package meta_test

import (
	"reflect"
	"testing"

	"github.com/longxi-go/gosr/pkg/annotation"
	"github.com/longxi-go/gosr/pkg/annotation/meta"
)

func TestMetaSchemaFieldTypesPreserveSemanticIntent(t *testing.T) {
	target, ok := reflect.TypeFor[meta.Target]().FieldByName("Value")
	if !ok || target.Type != reflect.TypeFor[[]annotation.Target]() {
		t.Fatal("Target must describe semantic declaration sites")
	}
	fallback, ok := reflect.TypeFor[meta.Attribute]().FieldByName("Default")
	if !ok || fallback.Type != reflect.TypeFor[annotation.StaticLiteral]() {
		t.Fatal("Attribute default must retain static source literal intent")
	}
	if reflect.TypeFor[meta.Definition]().NumField() != 0 || reflect.TypeFor[meta.Repeatable]().NumField() != 0 {
		t.Fatal("meta flags must not introduce undocumented attributes")
	}
}
