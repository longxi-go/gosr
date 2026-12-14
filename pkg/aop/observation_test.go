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

func TestObservationArgumentsCopySlotsAndKeepGoReferenceSemantics(t *testing.T) {
	value := []string{"original"}
	args := []aop.Argument{aop.NewArgument(aop.Parameter{}, aop.ValueOf(value))}
	observation := aop.NewObservation(aop.FunctionSignature{}, args)
	args[0] = args[0].WithValue(aop.ValueOf("overwritten input"))
	snapshot := observation.Arguments()
	snapshot[0] = snapshot[0].WithValue(aop.ValueOf("overwritten output"))
	observed, err := aop.ValueAs[[]string](observation.Arguments()[0].Value())
	if err != nil {
		t.Fatal(err)
	}
	if observed[0] != "original" {
		t.Fatal("observation argument slots share mutable backing storage")
	}
	value[0] = "shared referent"
	observed, err = aop.ValueAs[[]string](observation.Arguments()[0].Value())
	if err != nil {
		t.Fatal(err)
	}
	if observed[0] != "shared referent" {
		t.Fatal("argument view changed ordinary Go reference semantics")
	}
}
