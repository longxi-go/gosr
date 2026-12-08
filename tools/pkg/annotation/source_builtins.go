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
	"go/token"

	core "github.com/longxi-go/gosr/pkg/annotation"
	aopannotation "github.com/longxi-go/gosr/pkg/annotation/aop"
	httpannotation "github.com/longxi-go/gosr/pkg/annotation/http"
	"github.com/longxi-go/gosr/pkg/annotation/ioc"
	"github.com/longxi-go/gosr/pkg/annotation/meta"
	"github.com/longxi-go/gosr/pkg/annotation/props"
)

const (
	reservedNamespaceFormat        = "annotation namespace %q is reserved for developer-defined annotations"
	invalidNamespaceFormat         = "invalid annotation namespace %q"
	invalidBuiltinFormat           = "invalid builtin annotation %s:%s: %w"
	conflictingBuiltinFormat       = "conflicting builtin annotation %s:%s: %s.%s and %s.%s"
	unknownBuiltinAnnotationFormat = "unknown builtin annotation %s:%s"
	invalidBuiltinAliasFormat      = "invalid builtin annotation alias %s:%q"
)

// The invocation owns this registry. It records explicit identities rather than
// searching packages or retaining caller-owned catalog slices.
type builtinRegistry map[string]map[string]core.Identity

func newBuiltinRegistry(additional []core.Builtin) (builtinRegistry, error) {
	bindings := append(meta.Builtins(), ioc.Builtins()...)
	bindings = append(bindings, props.Builtins()...)
	bindings = append(bindings, httpannotation.Builtins()...)
	bindings = append(bindings, aopannotation.Builtins()...)
	bindings = append(bindings, additional...)
	registry := make(builtinRegistry)
	for _, binding := range bindings {
		if !token.IsIdentifier(binding.Namespace) || binding.Namespace == blankIdentifier {
			return nil, fmt.Errorf(invalidNamespaceFormat, binding.Namespace)
		}
		if binding.Namespace == core.CustomNamespace {
			return nil, fmt.Errorf(reservedNamespaceFormat, binding.Namespace)
		}
		definition := binding.Definition
		if err := definition.Validate(); err != nil {
			return nil, fmt.Errorf(invalidBuiltinFormat, binding.Namespace, definition.Name, err)
		}
		if err := registry.bind(binding.Namespace, definition.Name, definition); err != nil {
			return nil, err
		}
		for _, alias := range binding.Aliases {
			if !token.IsIdentifier(alias) || alias == blankIdentifier {
				return nil, fmt.Errorf(invalidBuiltinAliasFormat, binding.Namespace, alias)
			}
			if err := registry.bind(binding.Namespace, alias, definition); err != nil {
				return nil, err
			}
		}
	}
	return registry, nil
}

func (registry builtinRegistry) bind(namespace, name string, definition core.Identity) error {
	definitions := registry[namespace]
	if definitions == nil {
		definitions = make(map[string]core.Identity)
		registry[namespace] = definitions
	}
	if previous, exists := definitions[name]; exists && previous != definition {
		return fmt.Errorf(conflictingBuiltinFormat, namespace, name,
			previous.PackagePath, previous.Name, definition.PackagePath, definition.Name)
	}
	definitions[name] = definition
	return nil
}
