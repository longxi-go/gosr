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

// These tokens define the source-annotation grammar. Keep parsing and schema
// metadata on the same spelling without exporting parser details as contracts.
const (
	attributeAssignment = '='
	attributeSeparator  = ','
	namespaceSeparator  = ':'
	qualifierSeparator  = '.'
	packageSeparator    = '/'
	listOpen            = '{'
	listClose           = '}'
	arrayOpen           = '['
	arrayClose          = ']'
	parenthesisOpen     = '('
	parenthesisClose    = ')'
	interpretedQuote    = '"'
	characterQuote      = '\''
	rawQuote            = '`'
	escapeCharacter     = '\\'
	lineFeed            = '\n'
	carriageReturn      = '\r'
)

const (
	trueLiteral             = "true"
	falseLiteral            = "false"
	blankIdentifier         = "_"
	dotImportName           = "."
	lineCommentPrefix       = "//"
	applicationSeparators   = string(namespaceSeparator) + string(attributeAssignment)
	unquotedStringForbidden = string(interpretedQuote) + string(rawQuote) +
		string(listOpen) + string(listClose) + string(lineFeed) + string(carriageReturn)
)
