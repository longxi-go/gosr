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

package aop_test

import (
	"testing"

	"github.com/longxi-go/gosr/pkg/annotation"
	"github.com/longxi-go/gosr/pkg/annotation/aop"
)

func TestCanonicalIdentitiesAndIndependentCatalogs(t *testing.T) {
	definitions := []annotation.Annotation{
		aop.Aspect{},
		aop.Pointcut{},
		aop.Around{},
		aop.Proxy{},
		aop.Observe{},
	}
	bindings := aop.Builtins()
	if len(bindings) != len(definitions) {
		t.Fatal("incomplete AOP catalog")
	}
	for i, definition := range definitions {
		identity := definition.Identity()
		if err := identity.Validate(); err != nil {
			t.Fatal(err)
		}
		if identity != bindings[i].Definition || bindings[i].Namespace != aop.Namespace || identity.PackagePath != aop.PackagePath {
			t.Fatalf("noncanonical definition: %#v", bindings[i])
		}
	}
	bindings[0].Definition.Name = "Changed"
	if aop.Builtins()[0].Definition != definitions[0].Identity() {
		t.Fatal("mutable catalog shared between compilers")
	}
}
