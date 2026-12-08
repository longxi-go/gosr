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

	"github.com/longxi-go/gosr/tools/pkg/packageload"
	"golang.org/x/tools/go/packages"
)

const (
	packageLoadErrorFormat        = "load annotation package %s: %w"
	packageCountFormat            = "annotation package %s resolved to %d packages"
	packageDiagnosticFormat       = "load annotation package %s: %s"
	missingPackageTypesFormat     = "annotation package %s has no type information"
	unresolvedImportPackageFormat = "cannot resolve Go import package name for %s"
)

const schemaLoadMode = packageload.RootSyntaxMode

func (c *SourceCompiler) load(path string) (*packages.Package, error) {
	pkg, err := c.checkedPackage(path)
	if err != nil {
		return nil, err
	}
	c.references[path] = true
	if err := c.recordPackage(pkg); err != nil {
		return nil, err
	}
	return pkg, nil
}

// checkedPackage resolves source without retaining a direct annotation import.
// Consulted transitive declarations contribute fingerprints through their caller.
func (c *SourceCompiler) checkedPackage(path string) (*packages.Package, error) {
	if err := c.ctx.Err(); err != nil {
		return nil, err
	}
	// 1. Reuse a complete checked graph from this source selection or load only
	// this schema root, leaving ordinary imports eligible for export data.
	pkg := c.cache.packages[path]
	if pkg == nil {
		loaded, err := packageload.Load(c.packageConfig(schemaLoadMode), path)
		if err != nil {
			return nil, fmt.Errorf(packageLoadErrorFormat, path, err)
		}
		if len(loaded) != 1 {
			return nil, fmt.Errorf(packageCountFormat, path, len(loaded))
		}
		pkg = loaded[0]
		c.cache.remember(loaded)
	}
	// 2. Defer only this root's application regions for first generation.
	// Dependency diagnostics and schema declaration failures remain fatal.
	var loadError error
	packages.Visit([]*packages.Package{pkg}, nil, func(p *packages.Package) {
		for _, problem := range p.Errors {
			if p == pkg && ignorableApplicationDiagnostic(pkg, problem) {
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
	return pkg, nil
}

func (c *SourceCompiler) packageName(path string) (string, error) {
	if err := c.ctx.Err(); err != nil {
		return "", err
	}
	if name := c.cache.names[path]; name != "" {
		return name, nil
	}
	packages, err := packageload.Load(c.packageConfig(packages.NeedName), path)
	if err != nil {
		return "", err
	}
	if len(packages) != 1 || packages[0].Name == "" {
		return "", fmt.Errorf(unresolvedImportPackageFormat, path)
	}
	c.cache.names[path] = packages[0].Name
	return packages[0].Name, nil
}
