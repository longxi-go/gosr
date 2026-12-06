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
	"go/token"
	"path"
	"path/filepath"
	"slices"

	core "github.com/longxi-go/gosr/pkg/annotation"
	"github.com/longxi-go/gosr/tools/pkg/packageload"
	"golang.org/x/tools/go/packages"
)

const unknownPositionOwnerFormat = "cannot identify source package for materialized position %s"

// Materialized locations use package identities rather than checkout paths.
// Live compiler diagnostics continue to retain their original filesystem paths.
func (c *SourceCompiler) portableUsage(usage core.Usage) (core.Usage, error) {
	usage.Attributes = slices.Clone(usage.Attributes)
	usage.Sources = slices.Clone(usage.Sources)
	positions := []*token.Position{&usage.Position}
	for i := range usage.Sources {
		positions = append(positions, &usage.Sources[i])
	}
	for i := range usage.Attributes {
		positions = append(positions, &usage.Attributes[i].Position)
	}
	for _, position := range positions {
		if !filepath.IsAbs(position.Filename) {
			position.Filename = filepath.ToSlash(position.Filename)
			continue
		}
		directory := filepath.Dir(position.Filename)
		packagePath := ""
		if pkg := c.cache.directories[directory]; pkg != nil {
			packagePath = pkg.PkgPath
		}
		if packagePath == "" {
			for _, dependency := range c.dependencies {
				if filepath.Clean(dependency.Path) == filepath.Clean(position.Filename) {
					packagePath = dependency.PackagePath
					break
				}
			}
		}
		if packagePath == "" {
			var err error
			packagePath, err = c.positionPackage(directory)
			if err != nil {
				return core.Usage{}, err
			}
		}
		position.Filename = path.Join(packagePath, filepath.Base(position.Filename))
	}
	return usage, nil
}

// Bare-AST consumers need only package metadata for an unborrowed usage site.
// This fallback does not type-check or traverse dependency source.
func (c *SourceCompiler) positionPackage(directory string) (string, error) {
	if found := c.cache.positionPackages[directory]; found != "" {
		return found, nil
	}
	config := c.packageConfig(packages.NeedName | packages.NeedFiles)
	config.Dir = directory
	loaded, err := packageload.Load(config, currentPackagePattern)
	if err != nil {
		return "", err
	}
	if len(loaded) != 1 || len(loaded[0].Errors) != 0 || loaded[0].PkgPath == "" {
		return "", fmt.Errorf(unknownPositionOwnerFormat, directory)
	}
	c.cache.positionPackages[directory] = loaded[0].PkgPath
	return loaded[0].PkgPath, nil
}
