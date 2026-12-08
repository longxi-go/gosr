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

package output

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/longxi-go/gosr/pkg/codegen/artifact"
)

const (
	stagingFilePattern   = ".codegen-*"
	stageFormat          = "stage %s: %w"
	stagingCleanupFormat = "staging cleanup: %w"
)

type stagedFiles map[string]string

func (s stagedFiles) stage(ctx context.Context, files []artifact.File) error {
	for _, file := range files {
		if err := ctx.Err(); err != nil {
			return err
		}
		// 1. Prepare the parent and retain ordinary permission bits from an
		// existing destination; missing files receive the publication default.
		if err := os.MkdirAll(filepath.Dir(file.Path), parentPermissions); err != nil {
			return err
		}
		mode, err := destinationMode(file.Path)
		if err != nil {
			return err
		}
		// 2. Stage beside the destination so replacement uses a same-directory
		// rename. Register ownership before writing so Commit can attempt cleanup
		// after any later failure.
		temp, err := os.CreateTemp(filepath.Dir(file.Path), stagingFilePattern)
		if err != nil {
			return err
		}
		s[file.Path] = temp.Name()
		// 3. Attempt close even after write or permission failure, retaining all
		// causes for the caller while leaving removal to Commit's cleanup.
		_, writeErr := temp.Write(file.Content)
		modeErr := temp.Chmod(mode)
		closeErr := temp.Close()
		if err := errors.Join(writeErr, modeErr, closeErr); err != nil {
			return fmt.Errorf(stageFormat, file.Path, err)
		}
	}
	return nil
}

func (s stagedFiles) cleanup() error {
	var result error
	paths := make([]string, 0, len(s))
	for path := range s {
		paths = append(paths, path)
	}
	// Deterministic cleanup also fixes the ordering of joined error causes.
	sort.Strings(paths)
	for _, path := range paths {
		if err := os.Remove(s[path]); err != nil && !os.IsNotExist(err) {
			result = errors.Join(result, fmt.Errorf(stagingCleanupFormat, err))
		}
	}
	return result
}
