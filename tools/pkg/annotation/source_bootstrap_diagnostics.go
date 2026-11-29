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
	"go/token"
	"strconv"
	"strings"

	"golang.org/x/tools/go/packages"
)

const sourcePositionSeparator = ":"

// applicationDiagnostic defers application function bodies and variable
// declarations to the consumer bootstrap checker. Schema imports, all type
// declarations, named scalar aliases, constraints and constants must pass here.
// Constant expressions can depend on variable or function types; type-reference
// resolution still checks those expressions before accepting an annotation.
func applicationDiagnostic(pkg *packages.Package, position string) bool {
	last := strings.LastIndex(position, sourcePositionSeparator)
	if last < 0 {
		return false
	}
	column, err := strconv.Atoi(position[last+1:])
	if err != nil {
		return false
	}
	rest := position[:last]
	last = strings.LastIndex(rest, sourcePositionSeparator)
	if last < 0 {
		return false
	}
	line, err := strconv.Atoi(rest[last+1:])
	if err != nil {
		return false
	}
	filename := rest[:last]
	for _, file := range pkg.Syntax {
		for _, declaration := range file.Decls {
			var region ast.Node
			switch declaration := declaration.(type) {
			case *ast.FuncDecl:
				if declaration.Body != nil {
					region = declaration.Body
				}
			case *ast.GenDecl:
				if declaration.Tok == token.VAR {
					region = declaration
				}
			}
			if region == nil {
				continue
			}

			start, end := pkg.Fset.Position(region.Pos()), pkg.Fset.Position(region.End())
			afterStart := line > start.Line || line == start.Line && column >= start.Column
			beforeEnd := line < end.Line || line == end.Line && column < end.Column
			if start.Filename == filename && afterStart && beforeEnd {
				return true
			}
		}
	}
	return false
}
