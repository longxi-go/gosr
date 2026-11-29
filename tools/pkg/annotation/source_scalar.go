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
	"strconv"
	"strings"

	core "github.com/longxi-go/gosr/pkg/annotation"
)

const (
	expectedStringLiteralMessage        = "expected string literal"
	invalidUnquotedStringLiteralMessage = "invalid unquoted string literal"
	expectedBooleanLiteralMessage       = "expected boolean literal"
	expectedTypeReferenceMessage        = "expected type reference"
)

func stringLiteral(text string, quoted bool) (string, error) {
	if text != "" && (text[0] == interpretedQuote || text[0] == rawQuote) {
		return strconv.Unquote(text)
	}
	if quoted || text == "" {
		return "", errors.New(expectedStringLiteralMessage)
	}
	if strings.ContainsAny(text, unquotedStringForbidden) {
		return "", errors.New(invalidUnquotedStringLiteralMessage)
	}
	return text, nil
}

func booleanLiteral(text string) (bool, error) {
	if text != trueLiteral && text != falseLiteral {
		return false, errors.New(expectedBooleanLiteralMessage)
	}
	return text == trueLiteral, nil
}

func referenceLiteral(text string) (core.Value, error) {
	expression := text
	var err error
	if text != "" && (text[0] == interpretedQuote || text[0] == rawQuote) {
		expression, err = strconv.Unquote(text)
	}
	if expression == "" {
		err = errors.New(expectedTypeReferenceMessage)
	}
	if err != nil {
		return core.Value{}, err
	}
	return core.Reference(core.TypeRef{
		Expression: expression,
	}), nil
}
