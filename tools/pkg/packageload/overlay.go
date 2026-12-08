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

package packageload

import (
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/packages"
)

const (
	overlayDirectoryPattern  = "gosr-package-overlay-*"
	overlayManifestName      = "overlay.json"
	overlayFlag              = "-overlay"
	overlayFlagPrefix        = overlayFlag + "="
	overlaySourceExtension   = ".go"
	overlayFilePermissions   = 0o600
	fileQueryPrefix          = "file="
	packageDriverEnvironment = "GOPACKAGESDRIVER"
	packageDriverDisabled    = "off"
	packageDriverExecutable  = "gopackagesdriver"
	goFlagsEnvironment       = "GOFLAGS"
	environmentSeparator     = "="
)

type overlayManifest struct {
	Replace map[string]string
}

// prepareRootOverlay gives the Go build and the root parser the same source
// bytes without marking every dependency export invalid in go/packages. Existing
// driver/overlay policies retain the native go/packages path.
func prepareRootOverlay(config *packages.Config, patterns []string) (func() error, error) {
	// 1. Preserve go/packages identity and driver semantics unless every input
	// can be represented by the native manifest.
	if !rootOverlayEligible(config, patterns) {
		return func() error {
			return nil
		}, nil
	}
	// 2. Materialize replacement bytes in a private directory. Every failure
	// cleans up immediately; success transfers cleanup to Load.
	temporary, err := os.MkdirTemp("", overlayDirectoryPattern)
	if err != nil {
		return nil, err
	}
	cleanup := func() error {
		return os.RemoveAll(temporary)
	}
	manifest := overlayManifest{
		Replace: make(map[string]string, len(config.Overlay)),
	}
	for path, source := range config.Overlay {
		destination := filepath.Join(temporary, strconv.Itoa(len(manifest.Replace))+overlaySourceExtension)
		if err := os.WriteFile(destination, source, overlayFilePermissions); err != nil {
			return nil, errors.Join(err, cleanup())
		}
		manifest.Replace[path] = destination
	}
	data, err := json.Marshal(manifest)
	if err != nil {
		return nil, errors.Join(err, cleanup())
	}
	filename := filepath.Join(temporary, overlayManifestName)
	if err := os.WriteFile(filename, data, overlayFilePermissions); err != nil {
		return nil, errors.Join(err, cleanup())
	}
	// 3. Route root parsing through the same bytes as the Go command, keeping
	// a caller-provided parser and clearing the original overlay to retain exports.
	overlay := config.Overlay
	parse := config.ParseFile
	config.ParseFile = func(fset *token.FileSet, filename string, source []byte) (*ast.File, error) {
		if replacement, ok := overlay[filename]; ok {
			source = replacement
		}
		if parse != nil {
			return parse(fset, filename, source)
		}
		return parser.ParseFile(fset, filename, source, parser.AllErrors|parser.ParseComments)
	}
	config.Overlay = nil
	config.BuildFlags = append(config.BuildFlags, overlayFlagPrefix+filename)
	return cleanup, nil
}

// rootOverlayEligible requires the entire overlay to use one loading path.
// A mixed manifest could lose alias matching or bypass a custom driver.
func rootOverlayEligible(config *packages.Config, patterns []string) bool {
	if len(config.Overlay) == 0 || config.Mode&packages.NeedTypes == 0 || config.Mode&packages.NeedDeps != 0 {
		return false
	}
	for filename := range config.Overlay {
		if !rootOverlayFileEligible(filename) {
			return false
		}
	}
	for _, flag := range append(strings.Fields(configEnvironment(config, goFlagsEnvironment)), config.BuildFlags...) {
		if flag == overlayFlag || strings.HasPrefix(flag, overlayFlagPrefix) {
			return false
		}
	}
	for _, pattern := range patterns {
		if strings.HasPrefix(pattern, fileQueryPrefix) {
			return false
		}
	}
	driver := configEnvironment(config, packageDriverEnvironment)
	if driver == packageDriverDisabled {
		return true
	}
	if driver != "" {
		return false
	}
	_, err := exec.LookPath(packageDriverExecutable)
	return err != nil
}

// The native manifest identifies paths, whereas go/packages also matches file
// identity. Keep its original loader whenever an alias could select other bytes.
func rootOverlayFileEligible(filename string) bool {
	if !filepath.IsAbs(filename) || filepath.Clean(filename) != filename {
		return false
	}
	resolved, err := filepath.EvalSymlinks(filename)
	if err != nil || resolved != filename {
		return false
	}
	info, err := os.Stat(filename)
	if err != nil || !info.Mode().IsRegular() || !singleLinkOverlayFile(info) {
		return false
	}
	// go/packages reads the original file before invoking ParseFile when its
	// Overlay map is absent. An unreadable original therefore needs its loader.
	file, err := os.Open(filename)
	if err != nil {
		return false
	}
	return file.Close() == nil
}

func configEnvironment(config *packages.Config, key string) string {
	if config.Env == nil {
		return os.Getenv(key)
	}
	// Match Go environment precedence: the last assignment wins.
	for _, entry := range slices.Backward(config.Env) {
		if value, ok := strings.CutPrefix(entry, key+environmentSeparator); ok {
			return value
		}
	}
	return ""
}
