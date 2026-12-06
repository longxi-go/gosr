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

	"github.com/longxi-go/gosr/pkg/codegen/artifact"
	"github.com/longxi-go/gosr/pkg/codegen/output"
)

func publishOwners(ctx context.Context, s *invocation) error {
	desired := make(map[string]bool)
	for _, file := range s.outputs {
		desired[file.Path] = true
		s.report.Files = append(s.report.Files, file.Path)
	}
	for _, path := range s.stale {
		if !desired[path] {
			s.report.Removed = append(s.report.Removed, path)
		}
	}
	set, err := artifact.New(s.outputs...)
	if err != nil {
		return err
	}
	options := output.Options{
		Owns:  ownsOutput,
		Stale: s.stale,
	}
	if s.options.Check {
		return output.Check(ctx, set, options)
	}
	return output.Commit(ctx, set, options)
}

func ownsOutput(_ string, source []byte) bool {
	return generator.Owns(source)
}
