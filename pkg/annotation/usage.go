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

package annotation

import "go/token"

// Origin explains an effective value independently of the value itself. Source
// tools retain absent optional attributes rather than inventing a zero default.
type Origin uint8

const (
	AbsentOrigin Origin = iota
	SuppliedOrigin
	DefaultOrigin
)

// AttributeValue retains an application's supplied state, literal and location.
// Present is true only for explicit input, including false, zero and empty forms.
// A default has DefaultOrigin and Present=false; an omitted optional attribute
// has AbsentOrigin and an invalid Value. Default positions refer to their schema
// literal, while absent attributes have no source position.
type AttributeValue struct {
	Name     string
	Value    Value
	Present  bool
	Origin   Origin
	Position token.Position
}

// Usage represents a validated application by canonical definition identity.
// Position locates the application, while per-attribute positions retain the
// provenance needed for precise diagnostics. Consumers own domain interpretation.
type Usage struct {
	// Sources retains all declaration locations folded into this effective
	// occurrence. An empty sequence denotes the single Position field.
	Sources    []token.Position
	Definition Identity
	Target     Target
	Attributes []AttributeValue
	Position   token.Position
}
