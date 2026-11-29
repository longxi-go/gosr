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

// ListenerName owns the canonical source schema name.
const ListenerName = "Listener"

// ListenName owns the canonical source schema name.
const ListenName = "Listen"

// Listener requests an event subscription for the Bean's statically declared
// result type implementing OnEvent(context.Context, E) error. It requires an
// explicit Bean declaration and does not register one. E remains a portable event
// contract; the consumer validates the exact signature and manages subscription.
//
// +at:annotation:meta.Definition
// +at:annotation:meta.Target={function,struct}
type Listener struct{}

// Listen requests a subscription for a receiver method with signature
// (context.Context, E) error on a statically known managed concrete owner.
// Free functions and orphan methods are invalid. Only an optional Order
// supplement is accepted, with omission inheriting the owner's event order.
//
// +at:annotation:meta.Definition
// +at:annotation:meta.Target={method}
type Listen struct{}
