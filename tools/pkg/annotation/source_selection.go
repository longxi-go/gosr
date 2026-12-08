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
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
)

const (
	goWorkEnvironment     = "GOWORK"
	goFlagsEnvironment    = "GOFLAGS"
	workspaceDisabled     = "off"
	vendorMode            = "vendor"
	readonlyMode          = "readonly"
	moduleFileName        = "go.mod"
	workspaceFileName     = "go.work"
	writableModuleFlag    = "-mod=mod"
	readonlyModuleFlag    = "-mod=readonly"
	moduleFlagPrefix      = "-mod="
	environmentAssignment = "="
)

func (c *SourceCompiler) environment(key string) string {
	// Match Go environment precedence: the last assignment wins.
	for _, entry := range slices.Backward(c.options.Env) {
		if value, ok := strings.CutPrefix(entry, key+environmentAssignment); ok {
			return value
		}
	}
	if c.options.Env != nil {
		return ""
	}
	return os.Getenv(key)
}

func (c *SourceCompiler) vendorSelected() bool {
	work := c.environment(goWorkEnvironment)
	if work != "" && work != workspaceDisabled {
		return directoryExists(filepath.Join(filepath.Dir(work), vendorMode))
	}
	directory, err := filepath.Abs(c.options.Dir)
	if err != nil {
		return false
	}
	module := ""
	for {
		if module == "" && fileExists(filepath.Join(directory, moduleFileName)) {
			module = directory
		}
		if work != workspaceDisabled && fileExists(filepath.Join(directory, workspaceFileName)) {
			return directoryExists(filepath.Join(directory, vendorMode))
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			break
		}
		directory = parent
	}
	return module != "" && directoryExists(filepath.Join(module, vendorMode))
}

func fileExists(path string) bool {
	stat, err := os.Stat(path)
	return err == nil && !stat.IsDir()
}

func directoryExists(path string) bool {
	stat, err := os.Stat(path)
	return err == nil && stat.IsDir()
}

func (c *SourceCompiler) packageConfig(mode packages.LoadMode) *packages.Config {
	// 1. Preserve build selection while preventing module metadata writes.
	flags := append([]string(nil), c.options.BuildFlags...)
	for index, flag := range flags {
		if flag == writableModuleFlag {
			flags[index] = readonlyModuleFlag
		}
	}
	// 2. Explicit flags follow GOFLAGS precedence. Infer vendor selection only
	// when neither source requested a module mode.
	selected := ""
	for _, flag := range append(strings.Fields(c.environment(goFlagsEnvironment)), flags...) {
		if value, ok := strings.CutPrefix(flag, moduleFlagPrefix); ok {
			selected = value
		}
	}
	if selected == "" && c.vendorSelected() {
		selected = vendorMode
	}
	// 3. All non-vendor selections load readonly, including an explicit mod mode.
	if selected != vendorMode {
		selected = readonlyMode
	}
	flags = append(flags, moduleFlagPrefix+selected)

	return &packages.Config{
		Context:    c.ctx,
		Dir:        c.options.Dir,
		Env:        c.options.Env,
		BuildFlags: flags,
		Overlay:    c.options.Overlay,
		Mode:       mode,
	}
}
