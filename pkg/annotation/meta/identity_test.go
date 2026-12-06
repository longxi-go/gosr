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
	"testing"

	"github.com/longxi-go/gosr/pkg/annotation"
	"github.com/longxi-go/gosr/pkg/annotation/meta"
)

func TestRuntimeIdentitiesMatchBuiltinCatalog(t *testing.T) {
	cases := []struct {
		value annotation.Annotation
		name  string
	}{
		{
			value: meta.Attribute{},
			name:  meta.AttributeName,
		},
		{
			value: meta.Definition{},
			name:  meta.DefinitionName,
		},
		{
			value: meta.Repeatable{},
			name:  meta.RepeatableName,
		},
		{
			value: meta.Target{},
			name:  meta.TargetName,
		},
	}
	catalog := meta.Builtins()
	for _, test := range cases {
		identity := test.value.Identity()
		if identity.PackagePath != meta.PackagePath || identity.Name != test.name {
			t.Fatalf("wrong runtime identity: %#v", identity)
		}
		found := false
		for _, binding := range catalog {
			if binding.Definition == identity {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("runtime type missing from builtin catalog: %#v", identity)
		}
	}
}
