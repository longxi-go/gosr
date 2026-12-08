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
	"fmt"

	core "github.com/longxi-go/gosr/pkg/annotation"
)

const (
	misplacedAnnotationNamespaceFormat = "annotation %s.%s is not registered in namespace %q"
	frameworkAnnotationInCustomFormat  = "framework annotation %s.%s cannot use the custom namespace"
)

// validateReference applies the same namespace contract to short names, aliases
// and full paths. A different spelling cannot turn a custom schema into a builtin
// or move a framework annotation into the custom namespace.
func (registry builtinRegistry) validateReference(namespace string, identity core.Identity) error {
	if namespace != core.CustomNamespace {
		for _, definition := range registry[namespace] {
			if definition == identity {
				return nil
			}
		}
		return fmt.Errorf(misplacedAnnotationNamespaceFormat, identity.PackagePath, identity.Name, namespace)
	}
	for _, definitions := range registry {
		for _, definition := range definitions {
			if definition == identity {
				return fmt.Errorf(frameworkAnnotationInCustomFormat, identity.PackagePath, identity.Name)
			}
		}
	}
	return nil
}
