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
	"errors"
	"testing"

	"github.com/longxi-go/gosr/pkg/aop"
)

func TestOutcomeKeepsBusinessErrorAndPanicSeparate(t *testing.T) {
	business := errors.New("order unavailable")
	returned := aop.ReturnedOutcome(business)
	if returned.State() != aop.Returned || returned.Error() != business {
		t.Fatal("returned outcome changed the business error")
	}
	panicValue := &struct {
		Code int
	}{
		Code: 7,
	}
	panicked := aop.PanickedOutcome(panicValue)
	value, ok := panicked.Panic()
	if panicked.State() != aop.Panicked || panicked.Error() != nil || !ok || value != panicValue {
		t.Fatal("panic was converted, lost or replaced")
	}
	aborted := aop.AbortedOutcome()
	if aborted.State() != aop.Aborted || aborted.Error() != nil {
		t.Fatal("goroutine termination was presented as a normal return")
	}
	if _, ok := returned.Panic(); ok {
		t.Fatal("ordinary error was classified as a panic")
	}
}

func TestFrameworkErrorKeepsClassificationAndOperationalCause(t *testing.T) {
	cause := errors.New("scope closed")
	failure := &aop.Error{
		Code:  aop.AdmissionRejected,
		Cause: cause,
	}
	if !errors.Is(failure, cause) || !errors.Is(failure, &aop.Error{
		Code: aop.AdmissionRejected,
	}) {
		t.Fatal("typed classification or original cause lost")
	}
	var classified *aop.Error
	combined := errors.Join(errors.New("business failure"), failure)
	if !errors.As(combined, &classified) || classified.Code != aop.AdmissionRejected {
		t.Fatal("combined causes are not inspectable")
	}
	if errors.Is(failure, &aop.Error{
		Code: aop.CleanupFailed,
	}) {
		t.Fatal("unrelated framework errors matched")
	}
}
