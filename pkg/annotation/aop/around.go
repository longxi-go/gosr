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

// AroundName identifies the controlled continuation schema.
const AroundName = "Around"

// Around binds an Aspect method to a selector. The compiler checks every selected
// method against the advice signature rather than using signatures as filters.
// Omitted order preserves the stable instance's Ordered contract; explicit zero
// is an ordinary ordering key and does not inherit PriorityOrdered membership.
//
// +at:annotation:meta.Definition
// +at:annotation:meta.Target={method}
type Around struct {
	// +at:annotation:meta.Attribute:name=value
	Value string

	// +at:annotation:meta.Attribute:name=order,optional=true
	Order int
}
