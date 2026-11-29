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
package ioc

// OrderName owns the canonical source schema name.
const OrderName = "Order"

// Order controls collection and event order, never construction priority or
// condition acceptance. A Bean defaults to zero. On a Listen method this value
// overrides only that method's numeric event order; omission inherits its owner.
// Stable ties use the consumer's deterministic identity ordering.
//
// +at:annotation:meta.Definition
// +at:annotation:meta.Target={function,struct,method}
type Order struct {
	// +at:annotation:meta.Attribute:name=value
	Value int
}
