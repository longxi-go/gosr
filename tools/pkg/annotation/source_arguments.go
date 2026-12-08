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
	"go/token"
	"strings"

	core "github.com/longxi-go/gosr/pkg/annotation"
)

const (
	unbalancedAnnotationLiteralMessage = "unbalanced annotation literal"
	expectedArgumentMessage            = "expected attribute assignment (name=value)"
	duplicateAttributeFormat           = "duplicate attribute %s"
	expectedListMessage                = "expected a one-dimensional list in braces"
)

// splitValues separates only top-level commas. Rune iteration supplies byte
// offsets for slicing the original UTF-8 text; closing stores expected delimiters.
func splitValues(text string) ([]string, error) {
	var values []string
	start := 0
	var closing []rune
	var quote rune
	escaped := false
	for index, char := range text {
		// 1. Quoted commas and delimiters are data. Raw quotes do not interpret
		// backslashes; interpreted and character quotes escape the next rune.
		if quote != 0 {
			if escaped {
				escaped = false
				continue
			}
			if char == escapeCharacter && quote != rawQuote {
				escaped = true
				continue
			}
			if char == quote {
				quote = 0
			}
			continue
		}
		// 2. Balance nested composites before treating a comma as a separator.
		switch char {
		case interpretedQuote, characterQuote, rawQuote:
			quote = char
		case listOpen:
			closing = append(closing, listClose)
		case arrayOpen:
			closing = append(closing, arrayClose)
		case parenthesisOpen:
			closing = append(closing, parenthesisClose)
		case listClose, arrayClose, parenthesisClose:
			if len(closing) == 0 || char != closing[len(closing)-1] {
				return nil, errors.New(unbalancedAnnotationLiteralMessage)
			}
			closing = closing[:len(closing)-1]
		case attributeSeparator:
			if len(closing) == 0 {
				values = append(values, strings.TrimSpace(text[start:index]))
				start = index + 1
			}
		}
	}
	// 3. Reject incomplete quotes and composites before returning the final item.
	if quote != 0 || len(closing) != 0 {
		return nil, errors.New(unbalancedAnnotationLiteralMessage)
	}
	if strings.TrimSpace(text) != "" {
		values = append(values, strings.TrimSpace(text[start:]))
	}
	return values, nil
}

func parseArguments(text string, shorthand bool) (map[string]string, error) {
	result := make(map[string]string)
	// Leading assignment syntax binds the complete expression to value; commas
	// inside that expression are validated by its eventual scalar/list parser.
	if strings.HasPrefix(text, string(attributeAssignment)) && shorthand {
		value := strings.TrimSpace(text[len(string(attributeAssignment)):])
		if _, err := splitValues(value); err != nil {
			return nil, err
		}
		result[core.ValueAttribute] = value
		return result, nil
	}
	parts, err := splitValues(text)
	if err != nil {
		return nil, err
	}
	for _, part := range parts {
		name, value, ok := strings.Cut(part, string(attributeAssignment))
		name = strings.TrimSpace(name)
		if !ok || (!token.IsIdentifier(name) && !token.Lookup(name).IsKeyword()) {
			return nil, errors.New(expectedArgumentMessage)
		}
		if _, exists := result[name]; exists {
			return nil, fmt.Errorf(duplicateAttributeFormat, name)
		}
		result[name] = strings.TrimSpace(value)
	}
	return result, nil
}

func listValues(text string) ([]string, error) {
	opening, closing := string(listOpen), string(listClose)
	if len(text) < len(opening)+len(closing) ||
		!strings.HasPrefix(text, opening) || !strings.HasSuffix(text, closing) {
		return nil, errors.New(expectedListMessage)
	}
	return splitValues(text[len(opening) : len(text)-len(closing)])
}
