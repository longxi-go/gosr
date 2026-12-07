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
	"sort"
	"strconv"
	"strings"

	"github.com/longxi-go/golayout/pkg/format"
	"github.com/longxi-go/gosr/pkg/codegen/generated"
)

const (
	dependencySourceFormat = "%s// annotation-source-sha256: %s\n\n//go:build %s\n\npackage %s\n"
	dependencyImportsStart = "\nimport (\n"
	dependencyImportsEnd   = ")\n"
	dependencyImportFormat = "_ %s\n"
)

const (
	invalidDependencyPackageNameFormat = "invalid dependency package name %q"
)

const (
	// DependencyFileName is the shared retention artifact owned by source compilation.
	DependencyFileName = "zz_annotations.import.gen.go"
	// DependencyBuildTag excludes schema-only imports from runtime builds.
	DependencyBuildTag = "annotation_dependencies"
	// DependencyGenerator gives every consumer the same retention artifact owner.
	DependencyGenerator generated.Generator = "gosr"
)

// DependencyOptions identifies the generated input's package so definitions in
// that package never introduce a forbidden self import.
type DependencyOptions struct {
	// PackageName is the output file's package-clause identifier.
	PackageName string
	// PackagePath excludes that owning package from retained imports. An empty
	// path cannot perform self-import exclusion; generators should supply it.
	PackagePath string
}

// DependencySource emits an owned-module input for go mod tidy's all-tags
// retention. The normal application build never imports schema-only libraries.
// This tag is an input for dependency retention, not an application build mode:
// schemas importing their consumer may create a cycle in an explicit tagged build.
// This method never writes files or changes go.mod; callers own persistence.
func (c *SourceCompiler) DependencySource(packageName string) ([]byte, error) {
	return c.DependencySourceFor(DependencyOptions{
		PackageName: packageName,
	})
}

// DependencySourceFor omits the owning package while retaining comment-only
// references to external schemas. The caller persists this tagged Go source.
// options identifies the output owner, not the referenced Schema package. Call
// after parsing the selected package's complete annotation set to retain all
// domains in one file rather than overwriting earlier domain imports.
func (c *SourceCompiler) DependencySourceFor(options DependencyOptions) ([]byte, error) {
	packageName := options.PackageName
	if !token.IsIdentifier(packageName) || packageName == blankIdentifier {
		return nil, fmt.Errorf(invalidDependencyPackageNameFormat, packageName)
	}
	paths := c.DependencyImports(options.PackagePath)
	var source strings.Builder
	fmt.Fprintf(&source, dependencySourceFormat, DependencyGenerator.Header(), c.sourceDigest(), DependencyBuildTag, packageName)
	if len(paths) > 0 {
		source.WriteString(dependencyImportsStart)
		for _, path := range paths {
			fmt.Fprintf(&source, dependencyImportFormat, strconv.Quote(path))
		}
		source.WriteString(dependencyImportsEnd)
	}
	return format.Source([]byte(source.String()), format.Options{})
}

// DependencyImports returns detached canonical retention references in stable
// order. Filtering here keeps all consumers aligned on self-import exclusion.
func (c *SourceCompiler) DependencyImports(packagePath string) []string {
	paths := make([]string, 0, len(c.references))
	for path := range c.references {
		if path != packagePath {
			paths = append(paths, path)
		}
	}
	sort.Strings(paths)
	return paths
}
