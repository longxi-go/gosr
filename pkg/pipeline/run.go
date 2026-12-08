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

package pipeline

import (
	"context"
	"fmt"
	"strings"
)

const (
	stepErrorFormat                 = "%s: %w"
	pipelineStepHasABlankNameFormat = "pipeline step %d has a blank name"
	pipelineStepIsNilFormat         = "pipeline step %d is nil"
)

// Run executes steps in caller-supplied order against the same state value. Pass
// a pointer when steps need to mutate shared invocation state. Cancellation is
// checked between steps; each step remains responsible for observing it while
// executing. The first failure stops execution and retains its cause.
// ctx must be non-nil. state is owned by the invocation; Run does not clone or
// roll it back. steps must be non-nil and have nonblank names used in diagnostics.
func Run[S any](ctx context.Context, state S, steps ...Step[S]) error {
	for index, step := range steps {
		// 1. Check admission between stages; an empty pipeline or cancellation
		// after the final stage does not replace a completed result.
		if err := ctx.Err(); err != nil {
			return err
		}
		// 2. Validate this stage before invoking it. Earlier stages are not
		// rolled back if a later declaration is invalid.
		if step == nil {
			return fmt.Errorf(pipelineStepIsNilFormat, index)
		}
		name := step.Name()
		if strings.TrimSpace(name) == "" {
			return fmt.Errorf(pipelineStepHasABlankNameFormat, index)
		}
		// 3. Execute against the same caller-owned state and retain the cause
		// with the sampled stage name. Stage-local cancellation belongs here.
		if err := step.Execute(ctx, state); err != nil {
			return fmt.Errorf(stepErrorFormat, name, err)
		}
	}
	return nil
}
