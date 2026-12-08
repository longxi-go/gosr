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
	"bytes"
	"context"
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"

	"github.com/longxi-go/gosr/tools/pkg/packageload"
	"golang.org/x/tools/go/packages"
)

const (
	currentPackage        = "."
	readOnlyModuleFlag    = "-mod=readonly"
	discoveryPhase        = "schema discovery"
	validationPhase       = "owner validation"
	emptyPackageFormat    = "package %s\n"
	dependencyOwnerFormat = "annotation generation requires an owner module selected by the current module or workspace: %s"
)

func (s *invocation) roots() []string {
	if len(s.options.Roots) == 0 {
		return []string{currentPackage}
	}
	return s.options.Roots
}

func (s *invocation) config(ctx context.Context, mode packages.LoadMode) *packages.Config {
	config := packageload.Config(ctx, s.options.Dir, s.overlay)
	config.Mode = mode
	config.Env = s.options.Env
	config.BuildFlags = append([]string{readOnlyModuleFlag}, s.options.BuildFlags...)
	return config
}

func discover(ctx context.Context, s *invocation) error {
	// 1. Resolve the owner root and translate overlay keys beneath its logical
	// alias to the physical paths returned by the Go loader.
	logical, physical, err := workingDirectory(s.options.Dir)
	if err != nil {
		return err
	}
	s.options.Dir = physical
	s.overlay = make(map[string][]byte, len(s.options.Overlay))
	for path, content := range s.options.Overlay {
		absolute, err := filepath.Abs(path)
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(logical, absolute)
		if err == nil && filepath.IsLocal(relative) {
			absolute = filepath.Join(physical, relative)
		}
		s.overlay[absolute] = bytes.Clone(content)
	}
	// 2. Discover without type checking so missing identity methods can be
	// generated. Only verified owned output may have its package name repaired.
	pkgs, err := packageload.Load(s.config(ctx, packageload.MetadataMode), s.roots()...)
	if err != nil {
		return err
	}
	repaired, err := s.bootstrapPackages(pkgs)
	if err != nil {
		return err
	}
	if repaired {
		pkgs, err = packageload.Load(s.config(ctx, packageload.MetadataMode), s.roots()...)
		if err != nil {
			return err
		}
	}
	if err := packageload.Errors(discoveryPhase, pkgs); err != nil {
		return err
	}
	// 3. Restrict publication to selected main modules, never dependency caches.
	for _, pkg := range pkgs {
		if pkg.Module == nil || !pkg.Module.Main {
			return fmt.Errorf(dependencyOwnerFormat, pkg.PkgPath)
		}
	}
	s.packages = pkgs
	return nil
}

func (s *invocation) readSource(path string) ([]byte, error) {
	if source, exists := s.overlay[path]; exists {
		return bytes.Clone(source), nil
	}
	return os.ReadFile(path)
}

func (s *invocation) source(path string) (sourceFile, error) {
	data, err := s.readSource(path)
	if err != nil {
		return sourceFile{}, err
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, data, parser.ParseComments|parser.SkipObjectResolution)
	return sourceFile{
		path:    path,
		ast:     file,
		fset:    fset,
		content: data,
	}, err
}
