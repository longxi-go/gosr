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
	"go/parser"
	"go/token"

	"golang.org/x/tools/go/packages"
)

const testSourceSuffix = "_test.go"

// Bootstrap only repairs the package clause of verified atctl output. Conflicts
// between handwritten files remain loader errors. No source is written here.
func (s *invocation) bootstrapPackages(pkgs []*packages.Package) (bool, error) {
	changed := false
	for _, pkg := range pkgs {
		name, err := s.handwrittenPackage(pkg.GoFiles)
		if err != nil {
			return false, err
		}
		if name == "" {
			continue
		}
		for _, path := range pkg.GoFiles {
			data, err := s.readSource(path)
			if err != nil {
				return false, err
			}
			if !generator.Owns(data) {
				continue
			}
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, path, data, parser.PackageClauseOnly)
			if err != nil {
				return false, err
			}
			if file.Name.Name == name {
				continue
			}
			start := fset.Position(file.Name.Pos()).Offset
			end := fset.Position(file.Name.End()).Offset
			updated := bytes.Clone(data[:start])
			updated = append(updated, []byte(name)...)
			updated = append(updated, data[end:]...)
			s.overlay[path] = updated
			changed = true
		}
	}
	return changed, nil
}

func (s *invocation) handwrittenPackage(paths []string) (string, error) {
	name := ""
	for _, path := range paths {
		data, err := s.readSource(path)
		if err != nil {
			return "", err
		}
		if generator.Owns(data) {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, data, parser.PackageClauseOnly)
		if err != nil {
			return "", err
		}
		// An ambiguous handwritten package name cannot authorize a repair.
		if name != "" && name != file.Name.Name {
			return "", nil
		}
		name = file.Name.Name
	}
	return name, nil
}
