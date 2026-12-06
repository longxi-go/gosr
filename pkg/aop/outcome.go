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

package aop

// Completion distinguishes a returned chain segment from panic and goroutine exit.
type Completion uint8

const (
	Returned Completion = iota + 1
	Panicked
	Aborted
)

// Outcome is node-local; an outer error mapping cannot mutate an earlier snapshot.
type Outcome struct {
	state      Completion
	err        error
	panicValue any
}

// ReturnedOutcome records the propagated chain error without wrapping it.
func ReturnedOutcome(err error) Outcome {
	return Outcome{
		state: Returned,
		err:   err,
	}
}

// PanickedOutcome retains the original panic value separately from errors.
func PanickedOutcome(value any) Outcome {
	return Outcome{
		state:      Panicked,
		panicValue: value,
	}
}

// AbortedOutcome describes Goexit-like termination without fabricating a result.
func AbortedOutcome() Outcome {
	return Outcome{
		state: Aborted,
	}
}

// State distinguishes method return, panic and goroutine termination.
func (o Outcome) State() Completion {
	return o.state
}

// Error retains the propagated error of a returned chain segment.
func (o Outcome) Error() error {
	return o.err
}

// Panic preserves the original panic value only for Panicked completion.
func (o Outcome) Panic() (any, bool) {
	return o.panicValue, o.state == Panicked
}
