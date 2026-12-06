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

import "path/filepath"

// Resolve the explicitly selected working directory before Go emits package
// paths. Output preflight still rejects symlinks beneath that physical root.
func workingDirectory(dir string) (logical, physical string, err error) {
	if dir == "" {
		dir = currentPackage
	}
	logical, err = filepath.Abs(dir)
	if err != nil {
		return "", "", err
	}
	physical, err = filepath.EvalSymlinks(logical)
	return logical, physical, err
}
