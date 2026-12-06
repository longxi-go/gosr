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

package option_test

import (
	"testing"

	"github.com/longxi-go/gosr/pkg/option"
)

func TestPresenceIsIndependentOfZeroValue(t *testing.T) {
	if !option.Some(false).IsSome() || option.Some(false).Unwrap() {
		t.Fatal("false must remain present")
	}
	if !option.Some(0).IsSome() || option.Some(0).Unwrap() != 0 {
		t.Fatal("zero must remain present")
	}
	if !option.Some("").IsSome() || option.Some("").Unwrap() != "" {
		t.Fatal("empty string must remain present")
	}
	var empty option.Option[int]
	if empty.IsSome() || option.None[int]().IsSome() {
		t.Fatal("zero Option and None must be absent")
	}
}

func TestSomeTypedNilRemainsPresent(t *testing.T) {
	var pointer *int
	value := option.Some(pointer)
	if !value.IsSome() || value.Unwrap() != nil {
		t.Fatal("typed nil must remain present")
	}
}

func TestUnwrapAbsentRejectsMisuse(t *testing.T) {
	defer func() {
		failure, ok := recover().(option.AbsentError)
		if !ok || failure.Error() != "option:absent" {
			t.Fatalf("unexpected panic: %#v", failure)
		}
	}()
	option.None[int]().Unwrap()
	t.Fatal("Unwrap returned for absent value")
}
