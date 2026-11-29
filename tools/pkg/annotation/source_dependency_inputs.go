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
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"

	core "github.com/longxi-go/gosr/pkg/annotation"
	"golang.org/x/tools/go/packages"
)

func (c *SourceCompiler) sourceContent(filename string) ([]byte, error) {
	if content, ok := c.options.Overlay[filename]; ok {
		return content, nil
	}
	return os.ReadFile(filename)
}

func (c *SourceCompiler) recordSource(path, filename string, content []byte, explicit bool) error {
	if filepath.Base(filename) == DependencyFileName {
		return nil
	}
	parsed, err := parser.ParseFile(token.NewFileSet(), filename, content, parser.ParseComments)
	if err != nil {
		return err
	}
	if !explicit && ast.IsGenerated(parsed) && !strings.Contains(string(content), core.UsagePrefix) {
		return nil
	}
	c.dependencies[filename] = Dependency{
		Path:        filename,
		PackagePath: path,
		Content:     append([]byte(nil), content...),
	}
	return nil
}

func (c *SourceCompiler) recordPackage(pkg *packages.Package) error {
	for _, filename := range pkg.GoFiles {
		content, err := c.sourceContent(filename)
		if err != nil {
			return err
		}
		if err := c.recordSource(pkg.PkgPath, filename, content, false); err != nil {
			return err
		}
	}
	return nil
}

// dependencyVisit tracks both type graphs and declaration references. Constants
// retain their source identity even after go/types folds an array length.
type dependencyVisit struct {
	types   map[types.Type]bool
	objects map[types.Object]bool
}

func (c *SourceCompiler) recordAttributeType(typ types.Type) error {
	return c.recordAttributeTypeSeen(typ, &dependencyVisit{
		types:   make(map[types.Type]bool),
		objects: make(map[types.Object]bool),
	})
}

func (c *SourceCompiler) recordAttributeTypeSeen(typ types.Type, seen *dependencyVisit) error {
	if seen.types[typ] {
		return nil
	}
	seen.types[typ] = true
	var object *types.TypeName
	switch named := typ.(type) {
	case *types.Named:
		object = named.Obj()
	case *types.Alias:
		object = named.Obj()
	}
	if object != nil {
		if err := c.recordObjectDependencies(object, seen); err != nil {
			return err
		}
	}
	if alias, ok := typ.(*types.Alias); ok {
		return c.recordAttributeTypeSeen(alias.Rhs(), seen)
	}
	// Unnamed composite references also need their local generated component
	// declarations retained; syntactic visibility checks cannot provide provenance.
	switch typ := typ.Underlying().(type) {
	case *types.Pointer:
		return c.recordAttributeTypeSeen(typ.Elem(), seen)
	case *types.Array:
		return c.recordAttributeTypeSeen(typ.Elem(), seen)
	case *types.Slice:
		return c.recordAttributeTypeSeen(typ.Elem(), seen)
	case *types.Map:
		if err := c.recordAttributeTypeSeen(typ.Key(), seen); err != nil {
			return err
		}
		return c.recordAttributeTypeSeen(typ.Elem(), seen)
	case *types.Chan:
		return c.recordAttributeTypeSeen(typ.Elem(), seen)
	}
	return nil
}

func (c *SourceCompiler) recordSourceObject(object types.Object) error {
	return c.recordObjectDependencies(object, &dependencyVisit{
		types:   make(map[types.Type]bool),
		objects: make(map[types.Object]bool),
	})
}

func (c *SourceCompiler) recordObjectDependencies(object types.Object, seen *dependencyVisit) error {
	if object == nil || object.Pkg() == nil {
		return nil
	}
	pkg := c.loadedSourcePackage(object.Pkg())
	if pkg == nil {
		return nil
	}
	// Independent package loads can produce equivalent objects in different type
	// universes. Use this syntax owner's object before comparing declaration IDs
	// or interpreting token positions in its file set.
	if object.Parent() == object.Pkg().Scope() {
		if canonical := pkg.Types.Scope().Lookup(object.Name()); canonical != nil {
			object = canonical
		}
	}
	if seen.objects[object] {
		return nil
	}
	seen.objects[object] = true
	if err := c.recordPackage(pkg); err != nil {
		return err
	}
	if err := c.recordDeclaration(pkg, object); err != nil {
		return err
	}
	var nested error
	visitDependency := func(node ast.Node) bool {
		if nested != nil {
			return false
		}
		// A function literal contributes its signature to static inference, while
		// its executable body contributes no compile-time type provenance.
		if _, body := node.(*ast.BlockStmt); body {
			return false
		}
		id, ok := node.(*ast.Ident)
		if !ok {
			return true
		}
		switch referenced := pkg.TypesInfo.Uses[id].(type) {
		case *types.TypeName:
			nested = c.recordAttributeTypeSeen(referenced.Type(), seen)
		case *types.Const, *types.Var, *types.Func:
			nested = c.recordObjectDependencies(referenced, seen)
		}
		return nested == nil
	}
	for _, expression := range declarationExpressions(pkg, object) {
		ast.Inspect(expression, visitDependency)
		if nested != nil {
			return nested
		}
	}
	return nil
}

func sourcePackage(pkg *packages.Package, path string, seen map[string]bool) *packages.Package {
	if pkg.PkgPath == path {
		return pkg
	}
	if seen[pkg.ID] {
		return nil
	}
	seen[pkg.ID] = true
	for _, imported := range pkg.Imports {
		if found := sourcePackage(imported, path, seen); found != nil {
			return found
		}
	}
	return nil
}

// A generated input declaration is semantically consulted even when neighboring
// generated application outputs are excluded to prevent recursive fingerprints.
func (c *SourceCompiler) recordDeclaration(pkg *packages.Package, object types.Object) error {
	filename := pkg.Fset.Position(object.Pos()).Filename
	if filename == "" {
		return nil
	}
	content, err := c.sourceContent(filename)
	if err != nil {
		return err
	}
	return c.recordSource(pkg.PkgPath, filename, content, true)
}

func (c *SourceCompiler) loadedSourcePackage(owner *types.Package) *packages.Package {
	var selected *packages.Package
	for _, root := range c.packages {
		if pkg := sourcePackage(root, owner.Path(), make(map[string]bool)); pkg != nil {
			if pkg.Types == owner {
				return pkg
			}
			selected = pkg
		}
	}
	return selected
}
