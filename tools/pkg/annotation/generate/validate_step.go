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
	"fmt"

	"github.com/longxi-go/gosr/tools/pkg/annotation"
	"github.com/longxi-go/gosr/tools/pkg/packageload"
)

const ownerValidationFormat = "%s: %w"

func validateOwners(ctx context.Context, s *invocation) error {
	// 1. Check all application declarations and bodies with the complete output.
	pkgs, err := packageload.Load(s.config(ctx, packageload.RootSyntaxMode), s.roots()...)
	if err != nil {
		return err
	}
	if err := packageload.Errors(validationPhase, pkgs); err != nil {
		return err
	}
	// 2. Reuse those checked identities to validate every runtime schema method,
	// including handwritten methods that did not produce an output file.
	compiler, err := annotation.NewSourceCompiler(ctx, annotation.SourceOptions{
		Dir:        s.options.Dir,
		Env:        s.options.Env,
		BuildFlags: s.options.BuildFlags,
		Overlay:    s.overlay,
		Packages:   pkgs,
	})
	if err != nil {
		return err
	}
	for _, owner := range s.owners {
		if err := compiler.ValidateRuntime(owner.identity); err != nil {
			return fmt.Errorf(ownerValidationFormat, owner.position, err)
		}
	}
	return nil
}
