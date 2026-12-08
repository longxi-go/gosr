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

import core "github.com/longxi-go/gosr/pkg/annotation"

// localAnnotationIdentity obtains canonical package identity from the same Go
// source selection used by type references. Package names and directory basenames
// are not import paths. The caller loads this exact schema afterward, so a missing
// local definition cannot fall back to an imported schema or a framework catalog.
func (f *SourceFile) localAnnotationIdentity(name string) (core.Identity, error) {
	pkg, err := f.localTypePackage()
	if err != nil {
		return core.Identity{}, err
	}
	identity := core.Identity{
		PackagePath: pkg.Path(),
		Name:        name,
	}
	if err := identity.Validate(); err != nil {
		return core.Identity{}, err
	}
	if err := f.compiler.builtins.validateReference(core.CustomNamespace, identity); err != nil {
		return core.Identity{}, err
	}
	return identity, nil
}
