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
	"fmt"

	"golang.org/x/tools/go/packages"
)

const (
	packageLoadErrorFormat        = "load annotation package %s: %w"
	packageCountFormat            = "annotation package %s resolved to %d packages"
	packageDiagnosticFormat       = "load annotation package %s: %s"
	missingPackageTypesFormat     = "annotation package %s has no type information"
	unresolvedImportPackageFormat = "cannot resolve Go import package name for %s"
)

const schemaLoadMode = packages.NeedName | packages.NeedFiles |
	packages.NeedCompiledGoFiles | packages.NeedSyntax | packages.NeedTypes |
	packages.NeedTypesInfo | packages.NeedImports | packages.NeedDeps |
	packages.NeedModule | packages.NeedTypesSizes

func (c *SourceCompiler) load(path string) (*packages.Package, error) {
	if loaded := c.packages[path]; loaded != nil {
		return loaded, nil
	}
	config := c.packageConfig(schemaLoadMode)
	loaded, err := packages.Load(config, path)
	if err != nil {
		return nil, fmt.Errorf(packageLoadErrorFormat, path, err)
	}
	if len(loaded) != 1 {
		return nil, fmt.Errorf(packageCountFormat, path, len(loaded))
	}
	pkg := loaded[0]
	var loadError error
	packages.Visit(loaded, nil, func(p *packages.Package) {
		for _, problem := range p.Errors {
			if p == pkg && problem.Kind == packages.TypeError && applicationDiagnostic(pkg, problem.Pos) {
				continue
			}
			if loadError == nil {
				loadError = fmt.Errorf(packageDiagnosticFormat, path, problem)
			}
		}
	})
	if loadError != nil {
		return nil, loadError
	}
	if pkg.Types == nil {
		return nil, fmt.Errorf(missingPackageTypesFormat, path)
	}
	c.packages[path] = pkg
	c.references[path] = true
	if err := c.recordPackage(pkg); err != nil {
		return nil, err
	}
	return pkg, nil
}

func (c *SourceCompiler) packageName(path string) (string, error) {
	if name := c.names[path]; name != "" {
		return name, nil
	}
	packages, err := packages.Load(c.packageConfig(packages.NeedName), path)
	if err != nil {
		return "", err
	}
	if len(packages) != 1 || packages[0].Name == "" {
		return "", fmt.Errorf(unresolvedImportPackageFormat, path)
	}
	c.names[path] = packages[0].Name
	return packages[0].Name, nil
}
