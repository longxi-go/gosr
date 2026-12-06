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

// +annotation:import:alias=meta,path="github.com/longxi-go/gosr/pkg/annotation/meta"
package aop

// ObserveName identifies read-only entry/exit observation in the same ordered chain.
const ObserveName = "Observe"

// Observe selects an Aspect method with signature
// func(aop.Observation) aop.ObservationExitFunc. The framework advances the
// downstream chain; the observer receives no continuation or veto capability.
//
// +at:annotation:meta.Definition
// +at:annotation:meta.Target={method}
type Observe struct {
	// +at:annotation:meta.Attribute:name=value
	Value string

	// +at:annotation:meta.Attribute:name=order,optional=true
	Order int
}
