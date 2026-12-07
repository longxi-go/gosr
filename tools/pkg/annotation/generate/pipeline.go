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

	"github.com/longxi-go/gosr/pkg/pipeline"
)

const (
	discoverStage = "discover schema owners"
	identityStage = "plan identity methods"
	renderStage   = "render owner methods"
	formatStage   = "format owner methods"
	validateStage = "validate owner overlay"
	outputStage   = "publish owner methods"
)

// Run validates the complete owner overlay before publishing any output.
// Selected package syntax is inspected; dependency AST graphs are not expanded.
// ctx must cover loading, validation and publication. options selects Schema
// owner roots and build inputs; Check compares existing output without writing.
// The Report describes work reached before an error, not a successful commit.
func Run(ctx context.Context, options Options) (Report, error) {
	state := &invocation{
		options: options,
	}
	err := pipeline.Run(ctx, state,
		pipeline.NewStep(discoverStage, discover),
		pipeline.NewStep(identityStage, planIdentities),
		pipeline.NewStep(renderStage, renderOwners),
		pipeline.NewStep(formatStage, formatOwners),
		pipeline.NewStep(validateStage, validateOwners),
		pipeline.NewStep(outputStage, publishOwners),
	)
	return state.report, err
}
