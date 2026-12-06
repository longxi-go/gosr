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
	args := []aop.Argument{
		{
			Value: value,
		},
	}
	observation := aop.NewObservation(aop.Signature{}, args)
	args[0].Value = "overwritten input"
	snapshot := observation.Args()
	snapshot[0].Value = "overwritten output"
	if observation.Args()[0].Value.([]string)[0] != "original" {
		t.Fatal("observation argument slots share mutable backing storage")
	}
	value[0] = "shared referent"
	if observation.Args()[0].Value.([]string)[0] != "shared referent" {
		t.Fatal("argument view changed ordinary Go reference semantics")
	}
}
