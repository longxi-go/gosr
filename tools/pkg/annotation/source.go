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
	"bytes"
	"context"
	"go/ast"
	"go/token"
	"slices"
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
// the invoking generator. Builtins extends the standard annotation, ioc, props,
// http and aop bindings. One namespace may contain definitions from several packages;
// conflicting namespace/name bindings are rejected instead of overriding one another.
// Custom is reserved for developer schemas referenced by current-package name,
// package alias or full path;
// it cannot receive builtin bindings. Explicit framework references retain their namespace.
type SourceOptions struct {
	Dir              string
	Env              []string
	BuildFlags       []string
	Overlay          map[string][]byte
	Builtins         []core.Builtin
	RejectedPrefixes []string
	// Packages may borrow a checked graph from this invocation's exact source
	// selection. Include syntax, types, type info and sizes; partial nodes only
	// supply import names. The compiler never mutates borrowed packages.
	Packages []*packages.Package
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
// concurrent use. Scope separates package provenance while retaining the same
// invocation's checked package and schema cache.
type SourceCompiler struct {
	options      SourceOptions
	builtins     builtinRegistry
	cache        *sourceCache
	dependencies map[string]Dependency
	references   map[string]bool
	ctx          context.Context
}

// NewSourceCompiler selects source inputs without executing package initialization
// or rewriting module metadata. Its context must cover the generator invocation.
// ctx must be non-nil. options selects the exact module/build/overlay inputs;
// mutable slices and overlay bytes are copied. Packages may share a checked,
// read-only graph from that same selection, not a different generator run.
func NewSourceCompiler(ctx context.Context, options SourceOptions) (*SourceCompiler, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	builtins, err := newBuiltinRegistry(options.Builtins)
	if err != nil {
		return nil, err
	}
	cache := newSourceCache(options.Packages)
	options.Env = slices.Clone(options.Env)
	options.BuildFlags = slices.Clone(options.BuildFlags)
	options.RejectedPrefixes = slices.Clone(options.RejectedPrefixes)
	overlay := make(map[string][]byte, len(options.Overlay))
	for path, source := range options.Overlay {
		overlay[path] = bytes.Clone(source)
	}
	options.Overlay = overlay
	options.Builtins = nil
	options.Packages = nil
	return &SourceCompiler{
		options:      options,
		builtins:     builtins,
		cache:        cache,
		dependencies: make(map[string]Dependency),
		references:   make(map[string]bool),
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
// fs owns the positions in file; both must describe the same parsed source.
// The returned SourceFile retains that AST for declaration-relative resolution.
func (c *SourceCompiler) File(fs *token.FileSet, file *ast.File) (*SourceFile, error) {
	return c.sourceFile(fs, file)
}
