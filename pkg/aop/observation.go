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

import "slices"

// Observation provides method metadata and argument snapshots without
// granting continuation or resource ownership.
type Observation struct {
	signature Signature
	arguments []Argument
}

// NewObservation isolates argument slots without granting continuation rights.
// signature is the selected method's immutable metadata. arguments describes
// this chain position's inputs; copying slots does not copy referenced objects.
func NewObservation(signature Signature, arguments []Argument) Observation {
	return Observation{
		signature: signature,
		arguments: slices.Clone(arguments),
	}
}

// Signature describes the selected logical method without invocation rights.
func (o Observation) Signature() Signature {
	return o.signature
}

// Arguments copies argument slots while retaining Go reference-value semantics.
func (o Observation) Arguments() []Argument {
	return slices.Clone(o.arguments)
}

// ObservationExitFunc receives the stable Outcome when its node exits by return,
// panic or goroutine termination. Returned includes a returned non-nil error;
// the state alone does not mean success. It cannot advance or veto the call.
type ObservationExitFunc = func(Outcome)

// Observer records entry and optionally exit without advancing or vetoing the call.
type Observer interface {
	// Observe reads entry metadata and optionally returns one exit callback.
	// A nil callback requests entry-only observation. The implementation
	// advances downstream after Observe returns; no Next capability is granted.
	Observe(Observation) ObservationExitFunc
}

// ObserveFunc adapts a generated owner-local observation bridge to Observer.
type ObserveFunc func(Observation) ObservationExitFunc

func (f ObserveFunc) Observe(observation Observation) ObservationExitFunc {
	return f(observation)
}
