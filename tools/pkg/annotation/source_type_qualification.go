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
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"maps"
	"regexp"
	"strconv"
	"strings"
)

const (
	typeReferenceSourceName = "type-reference"
)

const (
	fullTypeAliasPrefix      = "__annotation_full_"
	canonicalTypePathPattern = `[\pL\pN_~.+\-]+(?:/[\pL\pN_~.+\-]+)+\.[\pL_][\pL\pN_]*`
)

var canonicalTypePath = regexp.MustCompile(canonicalTypePathPattern)

type quotedRegion struct {
	start int
	end   int
}

func qualifyFullReferences(expression string, aliases map[string]string) string {
	// 1. Protect literal and comment regions; path-like text in struct tags or
	// quoted array-bound expressions must retain its original bytes.
	fs := token.NewFileSet()
	file := fs.AddFile(typeReferenceSourceName, -1, len(expression))
	var scan scanner.Scanner
	scan.Init(file, []byte(expression), nil, scanner.ScanComments)
	var protected []quotedRegion
	for {
		position, kind, literal := scan.Scan()
		if kind == token.EOF {
			break
		}
		if kind == token.STRING || kind == token.CHAR || kind == token.COMMENT {
			offset := file.Offset(position)
			protected = append(protected, quotedRegion{
				start: offset,
				end:   offset + len(literal),
			})
		}
	}
	// 2. Replace canonical package paths with collision-free Go identifiers.
	var result strings.Builder
	last, index := 0, 0
	replacements := make(map[string]string)
	for _, match := range canonicalTypePath.FindAllStringIndex(expression, -1) {
		inside := false
		for _, region := range protected {
			if match[0] >= region.start && match[0] < region.end {
				inside = true
				break
			}
		}
		if inside {
			continue
		}
		reference := expression[match[0]:match[1]]
		dot := strings.LastIndex(reference, string(qualifierSeparator))
		alias := fullTypeAliasPrefix + strconv.Itoa(index)
		for aliases[alias] != "" || strings.Contains(expression, alias) {
			index++
			alias = fullTypeAliasPrefix + strconv.Itoa(index)
		}
		index++
		aliases[alias] = reference[:dot]
		replacements[alias+reference[dot:]] = reference
		result.WriteString(expression[last:match[0]])
		result.WriteString(alias)
		result.WriteString(reference[dot:])
		last = match[1]
	}
	result.WriteString(expression[last:])
	qualified := result.String()
	parsed, err := parser.ParseExpr(qualified)
	if err != nil {
		return qualified
	}
	// 3. Keep rewrites only in type positions. A division expression in an
	// array bound can resemble a package path and must remain Go arithmetic.
	permitted := make(map[string]bool)
	typePositionAliases(parsed, permitted)
	for rewritten, original := range replacements {
		alias := rewritten[:strings.Index(rewritten, string(qualifierSeparator))]
		if !permitted[alias] {
			qualified = strings.ReplaceAll(qualified, rewritten, original)
			delete(aliases, alias)
		}
	}
	return qualified
}

func typePositionAliases(expression ast.Expr, aliases map[string]bool) {
	fields := func(list *ast.FieldList) {
		if list == nil {
			return
		}
		for _, field := range list.List {
			typePositionAliases(field.Type, aliases)
		}
	}
	switch expression := expression.(type) {
	case *ast.SelectorExpr:
		if qualifier, ok := expression.X.(*ast.Ident); ok {
			aliases[qualifier.Name] = true
		}
	case *ast.ArrayType:
		typePositionAliases(expression.Elt, aliases)
	case *ast.StarExpr:
		typePositionAliases(expression.X, aliases)
	case *ast.MapType:
		typePositionAliases(expression.Key, aliases)
		typePositionAliases(expression.Value, aliases)
	case *ast.ChanType:
		typePositionAliases(expression.Value, aliases)
	case *ast.FuncType:
		fields(expression.Params)
		fields(expression.Results)
	case *ast.StructType:
		fields(expression.Fields)
	case *ast.InterfaceType:
		fields(expression.Methods)
	case *ast.ParenExpr:
		typePositionAliases(expression.X, aliases)
	case *ast.Ellipsis:
		typePositionAliases(expression.Elt, aliases)
	case *ast.IndexExpr:
		typePositionAliases(expression.X, aliases)
		typePositionAliases(expression.Index, aliases)
	case *ast.IndexListExpr:
		typePositionAliases(expression.X, aliases)
		for _, index := range expression.Indices {
			typePositionAliases(index, aliases)
		}
	}
}

// normalizedReference returns the same parsed syntax and alias bindings to
// visibility validation and semantic resolution without merging their walkers.
func (f *SourceFile) normalizedReference(expression string) (ast.Expr, map[string]string, error) {
	aliases := make(map[string]string)
	maps.Copy(aliases, f.goAliases)
	maps.Copy(aliases, f.aliases)
	qualified := qualifyFullReferences(expression, aliases)
	parsed, err := parser.ParseExpr(qualified)
	return parsed, aliases, err
}
