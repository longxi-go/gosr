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
	"context"
	"os"
	"path/filepath"

	"github.com/longxi-go/golayout/pkg/format"
	"github.com/longxi-go/golayout/pkg/header"
)

const (
	noticeDirectory = "codequality"
	noticeFile      = "HEADER"
)

func formatOwners(ctx context.Context, s *invocation) error {
	for index := range s.outputs {
		if err := ctx.Err(); err != nil {
			return err
		}
		file := &s.outputs[index]
		group := s.groups[index]
		notice, err := os.ReadFile(filepath.Join(group.pkg.Module.Dir, noticeDirectory, noticeFile))
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if len(notice) > 0 {
			file.Content, err = header.Source(file.Content, notice)
			if err != nil {
				return err
			}
		}
		file.Content, err = format.Source(file.Content, format.Options{
			LangVersion: file.GoVersion,
		})
		if err != nil {
			return err
		}
		s.overlay[file.Path] = file.Content
	}
	return nil
}
