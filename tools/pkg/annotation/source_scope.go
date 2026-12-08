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
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"

	"github.com/longxi-go/gosr/tools/pkg/packageload"
	"golang.org/x/tools/go/packages"
)

const (
	currentPackagePattern         = "."
	missingSourcePositionMessage  = "local references require file source positions"
	unresolvedLocalPackageMessage = "cannot resolve local type package"
)

func (f *SourceFile) siblingType(name string) (bool, error) {
	directory, err := f.sourceDirectory()
	if err != nil || directory == "" {
		return false, err
	}
	if pkg := f.compiler.cache.directories[directory]; pkg != nil {
		_, exists := pkg.Types.Scope().Lookup(name).(*types.TypeName)
		return exists, nil
	}
	config := f.compiler.packageConfig(packages.NeedName | packages.NeedFiles)
	config.Dir = directory
	loaded, err := packageload.Load(config, currentPackagePattern)
	if err != nil {
		return false, err
	}
	for _, pkg := range loaded {
		for _, path := range pkg.GoFiles {
			source, ok := f.compiler.options.Overlay[path]
			if !ok {
				source, err = os.ReadFile(path)
				if err != nil {
					return false, err
				}
			}
			syntax, err := parser.ParseFile(token.NewFileSet(), path, source, 0)
			if err != nil {
				return false, err
			}
			for _, decl := range syntax.Decls {
				gen, ok := decl.(*ast.GenDecl)
				if !ok || gen.Tok != token.TYPE {
					continue
				}
				for _, spec := range gen.Specs {
					if spec.(*ast.TypeSpec).Name.Name == name {
						return true, nil
					}
				}
			}
		}
	}
	return false, nil
}

func (f *SourceFile) localTypePackage() (*types.Package, error) {
	directory, err := f.sourceDirectory()
	if err != nil {
		return nil, err
	}
	if directory == "" {
		return nil, errors.New(missingSourcePositionMessage)
	}
	if pkg := f.compiler.cache.directories[directory]; pkg != nil {
		return pkg.Types, nil
	}
	config := f.compiler.packageConfig(packages.NeedName)
	config.Dir = directory
	loaded, err := packageload.Load(config, currentPackagePattern)
	if err != nil {
		return nil, err
	}
	if len(loaded) != 1 || loaded[0].PkgPath == "" {
		return nil, errors.New(unresolvedLocalPackageMessage)
	}
	original := f.compiler.options.Dir
	f.compiler.options.Dir = directory
	pkg, err := f.compiler.load(loaded[0].PkgPath)
	f.compiler.options.Dir = original
	if err != nil {
		return nil, err
	}
	return pkg.Types, nil
}

// sourceDirectory uses the physical input file, not a //line diagnostic filename:
// changing diagnostic coordinates must never change a reference's Go package.
// Relative parser filenames belong to the compiler's invocation directory, which
// may differ from the process directory. An empty result means no file context.
func (f *SourceFile) sourceDirectory() (string, error) {
	if f.fset == nil {
		return "", nil
	}
	filename := f.fset.PositionFor(f.ast.Pos(), false).Filename
	if filename == "" {
		return "", nil
	}
	if !filepath.IsAbs(filename) {
		filename = filepath.Join(f.compiler.options.Dir, filename)
	}
	return filepath.Abs(filepath.Dir(filename))
}
