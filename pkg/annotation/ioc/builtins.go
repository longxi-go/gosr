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

package ioc

import "github.com/longxi-go/gosr/pkg/annotation"

// Builtins returns fresh shorthand bindings for this package's standard schemas.
// Generators can combine them with bindings from other definition packages
// without changing canonical schema identity.
func Builtins() []annotation.Builtin {
	names := []string{
		BeanName,
		ComponentName,
		InjectName,
		ParamName,
		ScopeName,
		QualifierName,
		ExposeName,
		PrimaryName,
		LazyName,
		DependsOnName,
		OrderName,
		ProfileName,
		ConditionalOnBeanName,
		ConditionalOnMissingBeanName,
		ConditionalOnPropertyName,
		ListenerName,
		ListenName,
	}
	bindings := make([]annotation.Builtin, 0, len(names))
	for _, name := range names {
		bindings = append(bindings, annotation.Builtin{
			Namespace: Namespace,
			Definition: annotation.Identity{
				PackagePath: PackagePath,
				Name:        name,
			},
		})
	}
	return bindings
}
