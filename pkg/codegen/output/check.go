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

	"github.com/longxi-go/gosr/pkg/codegen/artifact"
)

const staleOutputFormat = "generated output is stale: %s"

// StaleError identifies the first output that needs replacement or removal.
type StaleError struct {
	Path string
}

func (e *StaleError) Error() string {
	return fmt.Sprintf(staleOutputFormat, e.Path)
}

// Check compares an artifact set without writing. It uses Commit's destination,
// parent-path and ownership checks, so identical bytes cannot hide an unsafe path.
func Check(ctx context.Context, set *artifact.Set, options Options) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if set == nil {
		return errors.New(artifactSetIsNilMessage)
	}
	plan, err := prepareCommit(ctx, set, options)
	if err != nil {
		return err
	}
	if len(plan.changes) != 0 {
		return &StaleError{
			Path: plan.changes[0].Path,
		}
	}
	if len(plan.stale) != 0 {
		return &StaleError{
			Path: plan.stale[0],
		}
	}
	return nil
}
