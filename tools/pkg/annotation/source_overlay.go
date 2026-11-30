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
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const conflictingSourceOverlayFormat = "conflicting overlay contents for annotation source %s"

// Source fingerprints must use the same file-identity selection as go/packages,
// including aliases of existing files. Ambiguous aliases cannot yield a stable
// correspondence between a checked declaration and its retained source bytes.
func (c *SourceCompiler) sourceContent(filename string) ([]byte, error) {
	var selected []byte
	found := false
	for path, content := range c.options.Overlay {
		if !sameSourceFile(path, filename) {
			continue
		}
		if found && !bytes.Equal(selected, content) {
			return nil, fmt.Errorf(conflictingSourceOverlayFormat, filename)
		}
		selected, found = content, true
	}
	if found {
		return selected, nil
	}
	return os.ReadFile(filename)
}

func sameSourceFile(path, filename string) bool {
	if path == filename {
		return true
	}
	// go/packages restricts identity matching to equal basenames; differently
	// named hard links are not selected as source overlays by its parser.
	if !strings.EqualFold(filepath.Base(path), filepath.Base(filename)) {
		return false
	}
	left, err := os.Stat(path)
	if err != nil {
		return false
	}
	right, err := os.Stat(filename)
	return err == nil && os.SameFile(left, right)
}
