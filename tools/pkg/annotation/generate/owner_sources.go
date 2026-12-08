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

package generate

import (
	"fmt"
	"go/ast"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/packages"
)

const ownerImportAlias = "gosrannotation"

type manualMethods struct {
	selected    bool
	constraints []string
}

type ownerSources struct {
	files  []sourceFile
	manual map[string]manualMethods
	names  map[string]bool
}

// Excluding handwritten method selections avoids emitting an unconditional
// method that would collide when a different build tag is enabled later.
func (m manualMethods) excluding(schema string) string {
	for _, expression := range m.constraints {
		excluded := fmt.Sprintf(constraintNotFormat, expression)
		if schema == "" {
			schema = excluded
		} else {
			schema = fmt.Sprintf(constraintAndFormat, schema, excluded)
		}
	}
	return schema
}

func (o ownerSources) importAlias() string {
	alias := ownerImportAlias
	for suffix := 1; o.names[alias]; suffix++ {
		alias = ownerImportAlias + strconv.Itoa(suffix)
	}
	return alias
}

func (s *invocation) ownerSources(pkg *packages.Package) (ownerSources, error) {
	result := ownerSources{
		manual: make(map[string]manualMethods),
		names:  make(map[string]bool),
	}
	// 1. Keep active files strict while also reserving names and handwritten
	// method selections from inactive variants. Test files do not own methods.
	selected := make(map[string]bool)
	for _, path := range pkg.GoFiles {
		selected[path] = true
	}
	paths := append(slices.Clone(pkg.GoFiles), pkg.IgnoredFiles...)
	slices.Sort(paths)
	for _, path := range slices.Compact(paths) {
		if filepath.Ext(path) != goSourceSuffix || strings.HasSuffix(path, testSourceSuffix) {
			continue
		}
		file, err := s.source(path)
		// Inactive source may contain syntax unavailable in this build. Its
		// partial AST can still reserve names; active source remains strict.
		if err != nil && selected[path] {
			return result, err
		}
		if file.ast == nil {
			continue
		}
		// 2. Remove only active owned methods from the validation overlay. Other
		// build selections retain their output and are never marked stale.
		if generator.Owns(file.content) {
			if selected[path] {
				s.stale = append(s.stale, path)
				s.overlay[path] = []byte(fmt.Sprintf(emptyPackageFormat, pkg.Name))
			}
			continue
		}
		// 3. Only active source declares schemas for this invocation; both active
		// and inactive handwritten source constrain generated methods.
		if selected[path] {
			result.files = append(result.files, file)
		}
		if err := result.inspect(file, selected[path]); err != nil {
			return result, err
		}
	}
	return result, nil
}

func (o *ownerSources) inspect(file sourceFile, selected bool) error {
	for _, declaration := range file.ast.Decls {
		switch value := declaration.(type) {
		case *ast.GenDecl:
			for _, spec := range value.Specs {
				switch item := spec.(type) {
				case *ast.TypeSpec:
					o.names[item.Name.Name] = true
				case *ast.ValueSpec:
					for _, name := range item.Names {
						o.names[name.Name] = true
					}
				}
			}
		case *ast.FuncDecl:
			if value.Recv == nil {
				o.names[value.Name.Name] = true
				continue
			}
			if value.Name.Name != identityName {
				continue
			}
			// Pointer receivers reserve the method too. Runtime validation, rather
			// than emission, reports their incompatible value-method contract.
			receiver := value.Recv.List[0].Type
			if pointer, ok := receiver.(*ast.StarExpr); ok {
				receiver = pointer.X
			}
			name, ok := receiver.(*ast.Ident)
			if !ok {
				continue
			}
			expression, err := sourceConstraint(file)
			if err != nil {
				return err
			}
			methods := o.manual[name.Name]
			methods.selected = methods.selected || selected
			methods.constraints = append(methods.constraints, expression)
			o.manual[name.Name] = methods
		}
	}
	return nil
}
