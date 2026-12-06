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
	"go/types"
	"path/filepath"

	core "github.com/longxi-go/gosr/pkg/annotation"
	"golang.org/x/tools/go/packages"
)

// sourceCache belongs to one source selection, never to the process. Usage
// scopes share checked graphs, but only explicitly consulted inputs are retained.
type sourceCache struct {
	packages         map[string]*packages.Package
	universes        map[*types.Package]*packages.Package
	directories      map[string]*packages.Package
	positionPackages map[string]string
	names            map[string]string
	schemas          map[core.Identity]cachedSchema
}

type cachedSchema struct {
	schema       *sourceSchema
	dependencies map[string]Dependency
	references   map[string]bool
}

func newSourceCache(roots []*packages.Package) *sourceCache {
	cache := &sourceCache{
		packages:         make(map[string]*packages.Package),
		universes:        make(map[*types.Package]*packages.Package),
		directories:      make(map[string]*packages.Package),
		positionPackages: make(map[string]string),
		names:            make(map[string]string),
		schemas:          make(map[core.Identity]cachedSchema),
	}
	cache.remember(roots)
	return cache
}

func (c *sourceCache) remember(roots []*packages.Package) {
	packages.Visit(roots, func(pkg *packages.Package) bool {
		if pkg.Name != "" {
			c.names[pkg.PkgPath] = pkg.Name
		}
		if pkg.Types == nil ||
			pkg.TypesInfo == nil ||
			pkg.TypesSizes == nil ||
			len(pkg.Syntax) == 0 {
			return true
		}
		// Independent loads may share a package path but never a file set.
		// Preserve every checked universe for object-position provenance.
		c.universes[pkg.Types] = pkg
		if c.packages[pkg.PkgPath] == nil {
			c.packages[pkg.PkgPath] = pkg
			for _, filename := range pkg.GoFiles {
				c.directories[filepath.Dir(filename)] = pkg
			}
		}
		return true
	}, nil)
}

// Scope starts an independent annotation input inventory using this invocation's
// shared analysis cache. Use one scope per generated package; do not use related
// scopes concurrently or reuse them across changes to source selection.
func (c *SourceCompiler) Scope() *SourceCompiler {
	return &SourceCompiler{
		options:      c.options,
		builtins:     c.builtins,
		cache:        c.cache,
		dependencies: make(map[string]Dependency),
		references:   make(map[string]bool),
		ctx:          c.ctx,
	}
}

func (c *SourceCompiler) useSchema(entry cachedSchema) *sourceSchema {
	for path, input := range entry.dependencies {
		c.dependencies[path] = input
	}
	for path := range entry.references {
		c.references[path] = true
	}
	return entry.schema
}
