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

import (
	"errors"
	"fmt"
)

const (
	missingTargetsMessage       = "annotation definition requires at least one semantic target"
	invalidTargetFormat         = "invalid or duplicate annotation target %q"
	invalidAttributeFormat      = "invalid or duplicate annotation attribute %q"
	attributeTypeFormat         = "attribute %q: %w"
	invalidAttributeTypeMessage = "attribute type must be a scalar, type reference or one-dimensional list"
	invalidDefaultFormat        = "attribute %q default does not match its Go field kind"
)

// Validate checks portable schema invariants without loading packages or running
// code. It does not replace Go assignability checks, accessibility checks or
// consumer rules such as rejecting a blank Bean name or validating a scope.
func (d Definition) Validate() error {
	// 1. Validate canonical identity and the closed set of semantic targets.
	if err := d.Identity.Validate(); err != nil {
		return err
	}
	if len(d.Targets) == 0 {
		return errors.New(missingTargetsMessage)
	}
	targets := make(map[Target]bool, len(d.Targets))
	for _, target := range d.Targets {
		if !target.valid() || targets[target] {
			return fmt.Errorf(invalidTargetFormat, target)
		}
		targets[target] = true
	}
	// 2. For each attribute, reject ambiguous keys before checking its shape
	// and default. Go assignability remains the source compiler's responsibility.
	attributes := make(map[string]bool, len(d.Attributes))
	for _, attribute := range d.Attributes {
		if attribute.Name == "" || attributes[attribute.Name] {
			return fmt.Errorf(invalidAttributeFormat, attribute.Name)
		}
		attributes[attribute.Name] = true
		if err := attribute.Type.validate(); err != nil {
			return fmt.Errorf(attributeTypeFormat, attribute.Name, err)
		}
		if attribute.Default != nil && !attribute.Type.accepts(*attribute.Default) {
			return fmt.Errorf(invalidDefaultFormat, attribute.Name)
		}
	}
	return nil
}

func (t AttributeType) validate() error {
	if t.NamedType != (Identity{}) {
		if err := t.NamedType.Validate(); err != nil {
			return err
		}
	}
	switch t.Kind {
	case StringKind, BoolKind, IntegerKind, FloatKind, TypeRefKind:
		if t.Element == nil {
			return nil
		}
	case ListKind:
		// Lists have one scalar/reference element shape; recursive lists are
		// outside the portable annotation grammar.
		if t.Element != nil && t.Element.Kind != ListKind {
			return t.Element.validate()
		}
	}
	return errors.New(invalidAttributeTypeMessage)
}

func (t AttributeType) accepts(value Value) bool {
	if t.Kind != value.kind {
		return false
	}
	if t.Kind == TypeRefKind {
		return value.reference.Validate() == nil
	}
	if t.Kind == ListKind {
		for _, item := range value.items {
			if !t.Element.accepts(item) {
				return false
			}
		}
	}
	return true
}
