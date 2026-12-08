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
	"go/constant"
	"go/scanner"
	"go/token"
	"slices"
	"strconv"
	"strings"
)

const invalidNumericLiteralMessage = "expected one static numeric literal"

// ValueKind closes the portable literal vocabulary. InvalidKind represents no
// effective value; false, zero and empty strings/lists have their own valid kind.
// Scalar width and named Go type remain in the schema's AttributeType.
type ValueKind uint8

const (
	InvalidKind ValueKind = iota
	StringKind
	BoolKind
	IntegerKind
	FloatKind
	TypeRefKind
	ListKind
)

// Value retains immutable literal data without an untyped bag or runtime object.
// Numeric spelling preserves precision beyond machine integers and floats; the
// source compiler checks assignability to the actual schema Go field type.
type Value struct {
	kind      ValueKind
	scalar    string
	reference TypeRef
	items     []Value
}

// String preserves empty text and placeholders without interpreting them.
func String(text string) Value {
	return Value{
		kind:   StringKind,
		scalar: text,
	}
}

// Bool keeps explicit false distinct from an absent value.
func Bool(value bool) Value {
	return Value{
		kind:   BoolKind,
		scalar: strconv.FormatBool(value),
	}
}

// Integer preserves a single Go integer literal, optionally preceded by a sign,
// without restricting its width to a particular schema field's representation.
func Integer(text string) (Value, error) {
	return number(text, token.INT, constant.Int, IntegerKind)
}

// Float preserves a static Go numeric literal as a floating-point value without
// rounding it through float64. Integer literals are also assignable to float
// fields; assignment bounds remain the source compiler's responsibility.
func Float(text string) (Value, error) {
	return number(text, token.FLOAT, constant.Float, FloatKind)
}

func number(text string, syntax token.Token, kind constant.Kind, result ValueKind) (Value, error) {
	// 1. Separate an optional unary sign from the token without normalizing
	// the original spelling retained for generated source.
	literal := text
	if strings.HasPrefix(literal, "+") || strings.HasPrefix(literal, "-") {
		literal = literal[1:]
	}
	// 2. Check lexical validity before constant conversion; the latter accepts
	// some spellings that cannot appear as a complete Go literal.
	if !numericLiteral(literal, syntax) || constant.MakeFromLiteral(literal, syntax, 0).Kind() != kind {
		return Value{}, errors.New(invalidNumericLiteralMessage)
	}
	return Value{
		kind:   result,
		scalar: text,
	}, nil
}

// Numeric conversion accepts some spellings outside Go's lexical grammar (for
// example a hexadecimal float without its mandatory exponent). Validate the
// complete token before conversion so preserved source remains valid Go syntax.
func numericLiteral(text string, syntax token.Token) bool {
	var lexical scanner.Scanner
	lexical.Init(token.NewFileSet().AddFile("", -1, len(text)), []byte(text), nil, 0)
	_, found, literal := lexical.Scan()
	allowed := found == syntax || syntax == token.FLOAT && found == token.INT
	return allowed && lexical.ErrorCount == 0 && literal == text
}

// Reference preserves semantic type intent. The source compiler, rather than
// this constructor, resolves accessibility, aliases and complete Go type syntax.
func Reference(reference TypeRef) Value {
	return Value{
		kind:      TypeRefKind,
		reference: reference,
	}
}

// List detaches the caller's sequence. Empty lists are values; they never mean
// omitted. Schema validation rejects nested or mixed-kind attribute lists.
func List(items ...Value) Value {
	return Value{
		kind:  ListKind,
		items: slices.Clone(items),
	}
}

// Kind lets consumers dispatch on the closed literal vocabulary.
func (v Value) Kind() ValueKind {
	return v.kind
}

// Scalar returns exact string/numeric text or canonical boolean text. Lists,
// references and absent values return false so type intent cannot become text.
func (v Value) Scalar() (string, bool) {
	switch v.kind {
	case StringKind, BoolKind, IntegerKind, FloatKind:
		return v.scalar, true
	default:
		return "", false
	}
}

// Reference returns the semantic type reference only for TypeRefKind.
func (v Value) Reference() (TypeRef, bool) {
	return v.reference, v.kind == TypeRefKind
}

// Items returns a detached list, preventing consumer mutation of shared values.
// Use Kind to distinguish an empty nil-backed list from another value form.
func (v Value) Items() []Value {
	return slices.Clone(v.items)
}
