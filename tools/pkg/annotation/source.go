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
	"context"
	"go/ast"
	"go/token"
	"sort"

	core "github.com/longxi-go/gosr/pkg/annotation"
	"github.com/longxi-go/gosr/pkg/annotation/meta"
	"golang.org/x/tools/go/packages"
)

const (
	corePackage = core.PackagePath
	metaPackage = meta.PackagePath
)

// SourceOptions uses the same module, workspace, vendor and overlay selection as
// the invoking generator. Builtins extends the standard annotation, ioc, props
// and http bindings. One namespace may contain definitions from several packages;
// conflicting namespace/name bindings are rejected instead of overriding one another.
type SourceOptions struct {
	Dir              string
	Env              []string
	BuildFlags       []string
	Overlay          map[string][]byte
	Builtins         []core.Builtin
	RejectedPrefixes []string
}

// Dependency records source bytes used to compile schemas or resolve their type
// references. Generators can fingerprint these inputs without modifying them.
type Dependency struct {
	Path        string
	PackagePath string
	Content     []byte
}

// SourceCompiler loads explicitly referenced schemas before generated methods
// exist. Create one compiler per generator invocation; it is not safe for
// concurrent use.
type SourceCompiler struct {
	options      SourceOptions
	builtins     builtinRegistry
	packages     map[string]*packages.Package
	schemas      map[core.Identity]*sourceSchema
	dependencies map[string]Dependency
	references   map[string]bool
	names        map[string]string
	ctx          context.Context
}

// NewSourceCompiler selects source inputs without executing package initialization
// or rewriting module metadata. Its context must cover the generator invocation.
func NewSourceCompiler(ctx context.Context, options SourceOptions) (*SourceCompiler, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	builtins, err := newBuiltinRegistry(options.Builtins)
	if err != nil {
		return nil, err
	}
	options.Builtins = nil
	return &SourceCompiler{
		options:      options,
		builtins:     builtins,
		packages:     make(map[string]*packages.Package),
		schemas:      make(map[core.Identity]*sourceSchema),
		dependencies: make(map[string]Dependency),
		references:   make(map[string]bool),
		names:        make(map[string]string),
		ctx:          ctx,
	}, nil
}

// Dependencies returns independent byte snapshots in deterministic path order.
func (c *SourceCompiler) Dependencies() []Dependency {
	paths := make([]string, 0, len(c.dependencies))
	for path := range c.dependencies {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	result := make([]Dependency, 0, len(paths))
	for _, path := range paths {
		dependency := c.dependencies[path]
		dependency.Content = append([]byte(nil), dependency.Content...)
		result = append(result, dependency)
	}
	return result
}

// File resolves file-local annotation imports. Imports anywhere in the file
// apply to that file only, independently of which declaration is parsed first.
func (c *SourceCompiler) File(fs *token.FileSet, file *ast.File) (*SourceFile, error) {
	return c.sourceFile(fs, file)
}
