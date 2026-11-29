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

	"github.com/longxi-go/gosr/pkg/annotation/http"
)

func TestBuiltinsExposeCanonicalHTTPIdentitiesAndOwnedAliases(t *testing.T) {
	expected := map[string]string{
		"Controller": "", "RequestMapping": "Request", "GetMapping": "Get", "PostMapping": "Post",
		"PutMapping": "Put", "PatchMapping": "Patch", "DeleteMapping": "Delete", "HeadMapping": "Head", "OptionsMapping": "Options",
	}
	first := http.Builtins()
	if len(first) != len(expected) {
		t.Fatalf("bindings = %d, want %d", len(first), len(expected))
	}
	for _, binding := range first {
		alias, ok := expected[binding.Definition.Name]
		if !ok || binding.Namespace != "http" || binding.Definition.PackagePath != "github.com/longxi-go/gosr/pkg/annotation/http" {
			t.Fatalf("unexpected HTTP binding: %#v", binding)
		}
		delete(expected, binding.Definition.Name)
		if alias == "" && len(binding.Aliases) != 0 || alias != "" && (len(binding.Aliases) != 1 || binding.Aliases[0] != alias) {
			t.Fatalf("wrong spelling aliases: %#v", binding)
		}
	}
	first[1].Aliases[0] = "Changed"
	first[0].Definition.Name = "Changed"
	again := http.Builtins()
	if again[0].Definition.Name != "Controller" || again[1].Aliases[0] != "Request" {
		t.Fatal("callers share mutable builtin metadata")
	}
}
