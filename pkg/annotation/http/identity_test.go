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

package http_test

import (
	"testing"

	"github.com/longxi-go/gosr/pkg/annotation"
	"github.com/longxi-go/gosr/pkg/annotation/http"
)

func TestRuntimeIdentitiesMatchBuiltinCatalog(t *testing.T) {
	cases := []struct {
		value annotation.Annotation
		name  string
	}{
		{
			value: http.Controller{},
			name:  http.ControllerName,
		},
		{
			value: http.DeleteMapping{},
			name:  http.DeleteMappingName,
		},
		{
			value: http.GetMapping{},
			name:  http.GetMappingName,
		},
		{
			value: http.HeadMapping{},
			name:  http.HeadMappingName,
		},
		{
			value: http.OptionsMapping{},
			name:  http.OptionsMappingName,
		},
		{
			value: http.PatchMapping{},
			name:  http.PatchMappingName,
		},
		{
			value: http.PostMapping{},
			name:  http.PostMappingName,
		},
		{
			value: http.PutMapping{},
			name:  http.PutMappingName,
		},
		{
			value: http.RequestMapping{},
			name:  http.RequestMappingName,
		},
	}
	catalog := http.Builtins()
	for _, test := range cases {
		identity := test.value.Identity()
		if identity.PackagePath != http.PackagePath || identity.Name != test.name {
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
