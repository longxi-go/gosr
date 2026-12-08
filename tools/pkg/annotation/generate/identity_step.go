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
	"context"
	"fmt"
	"go/ast"
	"go/token"
	"path/filepath"
	"slices"
	"strings"

	"github.com/longxi-go/gosr/tools/pkg/annotation"
	"golang.org/x/tools/go/packages"
)

const (
	identityName        = "Identity"
	ownerConflictFormat = "%s: schema Identity is a field; rename the field before generating runtime methods"
)

func planIdentities(ctx context.Context, s *invocation) error {
	compiler, err := annotation.NewSourceCompiler(ctx, annotation.SourceOptions{
		Dir:        s.options.Dir,
		Env:        s.options.Env,
		BuildFlags: s.options.BuildFlags,
		Overlay:    s.overlay,
	})
	if err != nil {
		return err
	}
	for _, pkg := range s.packages {
		if err := s.planPackage(compiler, pkg); err != nil {
			return err
		}
	}
	slices.SortFunc(s.groups, func(left, right *ownerGroup) int {
		return strings.Compare(left.path, right.path)
	})
	return nil
}

func (s *invocation) planPackage(compiler *annotation.SourceCompiler, pkg *packages.Package) error {
	// 1. Inventory handwritten methods and names across active and inactive
	// source before assigning generated files and import aliases.
	sources, err := s.ownerSources(pkg)
	if err != nil {
		return err
	}
	groups := make(map[string]*ownerGroup)
	// 2. Discover active schemas and group missing methods by effective build
	// selection; inactive handwritten methods must still exclude their variants.
	for _, file := range sources.files {
		source, err := compiler.File(file.fset, file.ast)
		if err != nil {
			return err
		}
		identities, err := source.Definitions(pkg.PkgPath)
		if err != nil {
			return err
		}
		constraint, err := sourceConstraint(file)
		if err != nil {
			return err
		}
		for _, identity := range identities {
			s.owners = append(s.owners, owner{
				identity: identity,
				position: schemaPosition(file, identity.Name),
			})
			if position := identityFieldPosition(file, identity.Name); position.IsValid() {
				return fmt.Errorf(ownerConflictFormat, position)
			}
			methods := sources.manual[identity.Name]
			// Validate selected handwritten signatures later against the complete
			// overlay; generating a replacement here would hide conflicts.
			if methods.selected {
				continue
			}
			generatedConstraint := methods.excluding(constraint)
			group := groups[generatedConstraint]
			if group == nil {
				group = &ownerGroup{
					pkg:        pkg,
					alias:      sources.importAlias(),
					dir:        filepath.Dir(file.path),
					constraint: generatedConstraint,
					path:       filepath.Join(filepath.Dir(file.path), outputName(generatedConstraint)),
				}
				groups[generatedConstraint] = group
				s.groups = append(s.groups, group)
			}
			group.names = append(group.names, identity.Name)
		}
	}
	// 3. Stabilize method order independently of source declaration order.
	for _, group := range groups {
		slices.Sort(group.names)
	}
	return nil
}

func identityFieldPosition(file sourceFile, name string) token.Position {
	for _, declaration := range file.ast.Decls {
		group, ok := declaration.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, spec := range group.Specs {
			typ, ok := spec.(*ast.TypeSpec)
			if !ok || typ.Name.Name != name {
				continue
			}
			structure, ok := typ.Type.(*ast.StructType)
			if !ok {
				continue
			}
			for _, field := range structure.Fields.List {
				for _, fieldName := range field.Names {
					if fieldName.Name == identityName {
						return file.fset.Position(fieldName.Pos())
					}
				}
			}
		}
	}
	return token.Position{}
}

func schemaPosition(file sourceFile, name string) token.Position {
	for _, declaration := range file.ast.Decls {
		group, ok := declaration.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, spec := range group.Specs {
			typ, ok := spec.(*ast.TypeSpec)
			if ok && typ.Name.Name == name {
				return file.fset.Position(typ.Pos())
			}
		}
	}
	return file.fset.Position(file.ast.Pos())
}
