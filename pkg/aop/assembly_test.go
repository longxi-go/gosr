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

	"github.com/longxi-go/gosr/pkg/aop"
)

func TestAssemblyDescriptionDetachesBindingOrder(t *testing.T) {
	bindings := []aop.BindingDescriptor{
		{
			ID:    "audit",
			Group: "security",
			Order: 100,
		},
	}
	assembly := aop.NewAssembly(aop.FunctionSignature{}, bindings)
	bindings[0].Order = -1
	copy := assembly.Bindings()
	copy[0].Group = "changed"
	if got := assembly.Bindings()[0]; got.Order != 100 || got.Group != "security" {
		t.Fatalf("assembly metadata changed: %+v", got)
	}
}
