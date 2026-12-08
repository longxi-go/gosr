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
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash"
	"path/filepath"
	"sort"

	"github.com/longxi-go/gosr/tools/pkg/packageload"
	"golang.org/x/tools/go/packages"
)

const (
	sourceFrameLengthBytes                    = 8
	loadAnnotationSourcesFormat               = "load annotation sources %s: %w"
	sourcePackageCountFormat                  = "annotation source package %s resolved to %d packages"
	snapshotLoadAnnotationSourcesFormat       = "load annotation sources %s: %s"
	readAnnotationSourceFormat                = "read annotation source %s: %w"
	annotationSourceInventoryChangedForFormat = "annotation source inventory changed for %s"
	annotationSourceChangedFormat             = "annotation source changed: %s/%s"
)

// SourceSnapshot records canonical package inputs by basename and digest. Paths
// remain portable across workspace, vendor and readonly module-cache selection.
type SourceSnapshot struct {
	PackagePath string
	Sources     map[string]string
}

// SourceSnapshots returns sorted detached maps; callers may persist or mutate
// them without changing this invocation's consulted source inventory.
func (c *SourceCompiler) SourceSnapshots() []SourceSnapshot {
	byPackage := make(map[string]map[string]string)
	for _, dependency := range c.dependencies {
		sources := byPackage[dependency.PackagePath]
		if sources == nil {
			sources = make(map[string]string)
			byPackage[dependency.PackagePath] = sources
		}
		sources[filepath.Base(dependency.Path)] = sourceContentDigest(dependency.Content)
	}
	paths := make([]string, 0, len(byPackage))
	for path := range byPackage {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	result := make([]SourceSnapshot, 0, len(paths))
	for _, path := range paths {
		result = append(result, SourceSnapshot{
			PackagePath: path,
			Sources:     byPackage[path],
		})
	}
	return result
}

// VerifySources reselects source files using this invocation's readonly loading
// policy. Explicit generated inputs remain required while incidental generated
// outputs cannot recursively invalidate their own provenance.
func (c *SourceCompiler) VerifySources(expected []SourceSnapshot) error {
	// 1. Reselect current files rather than trusting cached package inventories.
	verifier, err := NewSourceCompiler(c.ctx, c.options)
	if err != nil {
		return err
	}
	for _, snapshot := range expected {
		loaded, err := packageload.Load(verifier.packageConfig(packages.NeedName|packages.NeedFiles), snapshot.PackagePath)
		if err != nil {
			return fmt.Errorf(loadAnnotationSourcesFormat, snapshot.PackagePath, err)
		}
		if len(loaded) != 1 {
			return fmt.Errorf(sourcePackageCountFormat, snapshot.PackagePath, len(loaded))
		}
		pkg := loaded[0]
		if len(pkg.Errors) > 0 {
			return fmt.Errorf(snapshotLoadAnnotationSourcesFormat, snapshot.PackagePath, pkg.Errors[0])
		}
		// 2. Previously consulted generated files remain explicit inputs; ordinary
		// generated neighbors still follow the incidental-output exclusion rule.
		for _, filename := range pkg.GoFiles {
			content, err := verifier.sourceContent(filename)
			if err != nil {
				return fmt.Errorf(readAnnotationSourceFormat, filename, err)
			}
			_, explicit := snapshot.Sources[filepath.Base(filename)]
			if err := verifier.recordSource(pkg.PkgPath, filename, content, explicit); err != nil {
				return err
			}
		}
		actual := make(map[string]string)
		for _, found := range verifier.SourceSnapshots() {
			if found.PackagePath == snapshot.PackagePath {
				actual = found.Sources
			}
		}
		// 3. Check additions/removals as well as changed bytes in existing inputs.
		if len(actual) != len(snapshot.Sources) {
			return fmt.Errorf(annotationSourceInventoryChangedForFormat, snapshot.PackagePath)
		}
		for name, digest := range snapshot.Sources {
			if actual[name] != digest {
				return fmt.Errorf(annotationSourceChangedFormat, snapshot.PackagePath, name)
			}
		}
	}
	return nil
}

func (c *SourceCompiler) sourceDigest() string {
	digest := sha256.New()
	// Frame each component so separators inside package paths or source cannot
	// collapse different inventories into the same serialized input.

	dependencies := c.Dependencies()
	sort.Slice(dependencies, func(i, j int) bool {
		if dependencies[i].PackagePath != dependencies[j].PackagePath {
			return dependencies[i].PackagePath < dependencies[j].PackagePath
		}
		return filepath.Base(dependencies[i].Path) < filepath.Base(dependencies[j].Path)
	})
	for _, input := range dependencies {
		frameSource(digest, input.PackagePath)
		frameSource(digest, filepath.Base(input.Path))
		frameSource(digest, string(input.Content))
	}

	return hex.EncodeToString(digest.Sum(nil))
}

func frameSource(digest hash.Hash, value string) {
	var length [sourceFrameLengthBytes]byte
	binary.BigEndian.PutUint64(length[:], uint64(len(value)))
	_, _ = digest.Write(length[:])
	_, _ = digest.Write([]byte(value))
}

func sourceContentDigest(content []byte) string {
	digest := sha256.Sum256(content)
	return hex.EncodeToString(digest[:])
}
