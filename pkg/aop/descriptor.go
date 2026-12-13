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

import (
	"go/token"
	"strings"

	"github.com/longxi-go/gosr/pkg/annotation"
)

// TypeKind describes a declared type's underlying category. It is not a Go type
// identity, an assignability test or a request for runtime reflection.
type TypeKind string

const (
	BooleanKind       TypeKind = "boolean"
	IntegerKind       TypeKind = "integer"
	UnsignedKind      TypeKind = "unsigned"
	FloatKind         TypeKind = "float"
	ComplexKind       TypeKind = "complex"
	StringKind        TypeKind = "string"
	PointerKind       TypeKind = "pointer"
	UnsafePointerKind TypeKind = "unsafe_pointer"
	ArrayKind         TypeKind = "array"
	SliceKind         TypeKind = "slice"
	MapKind           TypeKind = "map"
	ChannelKind       TypeKind = "channel"
	FunctionKind      TypeKind = "function"
	StructKind        TypeKind = "struct"
	InterfaceKind     TypeKind = "interface"
)

// TypeDefinition is produced by static Go type analysis. Display includes type
// arguments and composite syntax; consumers must not parse it as an identity key.
type TypeDefinition struct {
	Kind        TypeKind
	Name        string
	PackagePath string
	Display     string
}

// TypeDescriptor is an immutable view of compiler-supplied declaration metadata.
// Additional structural readers can be added without requiring external runtime
// implementations or inspecting the business value.
type TypeDescriptor struct {
	definition TypeDefinition
}

// NewType validates a portable static descriptor without resolving Go source.
// definition must supply a supported Kind and nonblank Display. Name and
// PackagePath identify named types; Display is descriptive, not an identity key.
func NewType(definition TypeDefinition) (TypeDescriptor, error) {
	validKind := false
	switch definition.Kind {
	case BooleanKind, IntegerKind, UnsignedKind, FloatKind, ComplexKind, StringKind,
		PointerKind, UnsafePointerKind, ArrayKind, SliceKind, MapKind, ChannelKind,
		FunctionKind, StructKind, InterfaceKind:
		validKind = true
	}
	validName := definition.Name == "" || token.IsIdentifier(definition.Name) && definition.Name != "_"
	validPackage := definition.PackagePath == "" || (annotation.Identity{
		PackagePath: definition.PackagePath,
		Name:        definition.Name,
	}).Validate() == nil
	if !validKind || !validName || !validPackage || strings.TrimSpace(definition.Display) == "" {
		return TypeDescriptor{}, &Error{
			Code: InvalidSignature,
		}
	}
	return TypeDescriptor{
		definition: definition,
	}, nil
}

// Kind returns the declared underlying category, not assignability information.
func (t TypeDescriptor) Kind() TypeKind {
	return t.definition.Kind
}

// Name returns the declared name, or empty for an unnamed composite type.
func (t TypeDescriptor) Name() string {
	return t.definition.Name
}

// PackagePath returns the declaring package, independent of source import aliases.
func (t TypeDescriptor) PackagePath() string {
	return t.definition.PackagePath
}

// String returns the compiler-supplied display spelling, including type arguments.
func (t TypeDescriptor) String() string {
	return t.definition.Display
}

// Parameter describes one business argument slot. A leading standard
// context.Context, receiver and framework-injected invocation are not included.
// A variadic ...T is represented as one []T slot.
type Parameter struct {
	Index    int
	Name     string
	Type     TypeDescriptor
	Variadic bool
}

// MethodIdentity is unique within an application's effective Bean definitions.
// Different exposed interfaces and short-lived instances retain the same key.
type MethodIdentity struct {
	BeanID string
	Name   string
}
