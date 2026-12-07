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
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/tools/go/packages"
)

const (
	sourcePositionSeparator    = ":"
	compilerSummaryPrefix      = "# "
	diagnosticLineSeparator    = "\n"
	diagnosticMessageSeparator = ": "
	diagnosticDetailIndent     = "\t"
)

// applicationDiagnostic defers application function bodies and variable
// declarations to the consumer bootstrap checker. Schema imports, all type
// declarations, named scalar aliases, constraints and constants must pass here.
// Constant expressions can depend on variable or function types; type-reference
// resolution still checks those expressions before accepting an annotation.
func applicationDiagnostic(pkg *packages.Package, position string) bool {
	// Split from the right so Windows drive letters stay in the filename.
	rest, columnText, found := strings.CutLast(position, sourcePositionSeparator)
	if !found {
		return false
	}
	column, err := strconv.Atoi(columnText)
	if err != nil {
		return false
	}
	filename, lineText, found := strings.CutLast(rest, sourcePositionSeparator)
	if !found {
		return false
	}
	line, err := strconv.Atoi(lineText)
	if err != nil {
		return false
	}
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
			if samePackageFile(pkg, start.Filename, filename) && afterStart && beforeEnd {
				return true
			}
		}
	}
	return false
}

func samePackageFile(pkg *packages.Package, actual, reported string) bool {
	if filepath.Clean(actual) == filepath.Clean(reported) {
		return true
	}
	if filepath.IsAbs(reported) {
		return false
	}
	for _, source := range pkg.GoFiles {
		candidate := filepath.Join(filepath.Dir(source), reported)
		if filepath.Clean(actual) == filepath.Clean(candidate) {
			return true
		}
	}
	return false
}

// go list -export can report the same failed root compilation as one ListError
// before go/types supplies positioned errors. Only defer its compiler summary
// when every diagnostic is inside an application region deferred by the schema
// loader; unrelated driver, import, syntax and declaration failures remain fatal.
func ignorableApplicationDiagnostic(pkg *packages.Package, problem packages.Error) bool {
	if problem.Kind == packages.TypeError {
		return applicationDiagnostic(pkg, problem.Pos)
	}
	if problem.Kind != packages.ListError || problem.Pos != "" {
		return false
	}
	summary, ok := strings.CutPrefix(problem.Msg, compilerSummaryPrefix+pkg.PkgPath+diagnosticLineSeparator)
	if !ok {
		return false
	}
	found := false
	for line := range strings.SplitSeq(summary, diagnosticLineSeparator) {
		if line == "" {
			continue
		}
		// The Go compiler indents continuation details (for example have/want)
		// beneath their positioned diagnostic. They cannot introduce a new error.
		if found && strings.HasPrefix(line, diagnosticDetailIndent) {
			continue
		}
		position, _, ok := strings.Cut(line, diagnosticMessageSeparator)
		if !ok || !applicationDiagnostic(pkg, position) {
			return false
		}
		found = true
	}
	return found
}
