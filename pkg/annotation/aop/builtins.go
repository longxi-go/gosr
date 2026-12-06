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

package aop

import "github.com/longxi-go/gosr/pkg/annotation"

// Builtins returns independent reference bindings for the standard AOP namespace.
func Builtins() []annotation.Builtin {
	names := []string{AspectName, PointcutName, AroundName, ProxyName, ObserveName}
	bindings := make([]annotation.Builtin, len(names))
	for i, name := range names {
		bindings[i] = annotation.Builtin{
			Namespace: Namespace,
			Definition: annotation.Identity{
				PackagePath: PackagePath,
				Name:        name,
			},
		}
	}
	return bindings
}
