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
	"go/types"

	core "github.com/longxi-go/gosr/pkg/annotation"
)

const (
	unsupportedAttributeLiteralMessage = "unsupported attribute literal"
)

func literal(text string, attribute core.AttributeType, goType types.Type, sizes types.Sizes) (core.Value, error) {
	switch attribute.Kind {
	case core.StringKind:
		value, err := stringLiteral(text, false)
		return core.String(value), err
	case core.BoolKind:
		value, err := booleanLiteral(text)
		return core.Bool(value), err
	case core.IntegerKind, core.FloatKind:
		var value core.Value
		var err error
		if attribute.Kind == core.IntegerKind {
			value, err = core.Integer(text)
		} else {
			value, err = core.Float(text)
		}
		if err != nil {
			return core.Value{}, err
		}
		if err = checkNumeric(text, goType, attribute.Kind, sizes); err != nil {
			return core.Value{}, err
		}
		return value, nil
	case core.TypeRefKind:
		return referenceLiteral(text)
	case core.ListKind:
		return listLiteral(text, attribute, goType, sizes)
	default:
		return core.Value{}, errors.New(unsupportedAttributeLiteralMessage)
	}
}

func listLiteral(text string, attribute core.AttributeType, goType types.Type, sizes types.Sizes) (core.Value, error) {
	parts, err := listValues(text)
	if err != nil {
		return core.Value{}, err
	}

	var element types.Type
	if slice, ok := goType.Underlying().(*types.Slice); ok {
		element = slice.Elem()
	}
	values := make([]core.Value, 0, len(parts))
	for _, part := range parts {
		value, err := literal(part, *attribute.Element, element, sizes)
		if err != nil {
			return core.Value{}, err
		}
		values = append(values, value)
	}
	return core.List(values...), nil
}
