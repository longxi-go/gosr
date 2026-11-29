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

package http

import "github.com/longxi-go/gosr/pkg/annotation"

// Builtins returns caller-owned HTTP reference bindings. Full and abbreviated
// names share one definition, including attribute, target and repetition rules.
func Builtins() []annotation.Builtin {
	return []annotation.Builtin{
		{
			Namespace: Namespace,
			Definition: annotation.Identity{
				PackagePath: PackagePath,
				Name:        ControllerName,
			},
		},
		{
			Namespace: Namespace,
			Definition: annotation.Identity{
				PackagePath: PackagePath,
				Name:        RequestMappingName,
			},
			Aliases: []string{RequestAlias},
		},
		{
			Namespace: Namespace,
			Definition: annotation.Identity{
				PackagePath: PackagePath,
				Name:        GetMappingName,
			},
			Aliases: []string{GetAlias},
		},
		{
			Namespace: Namespace,
			Definition: annotation.Identity{
				PackagePath: PackagePath,
				Name:        PostMappingName,
			},
			Aliases: []string{PostAlias},
		},
		{
			Namespace: Namespace,
			Definition: annotation.Identity{
				PackagePath: PackagePath,
				Name:        PutMappingName,
			},
			Aliases: []string{PutAlias},
		},
		{
			Namespace: Namespace,
			Definition: annotation.Identity{
				PackagePath: PackagePath,
				Name:        PatchMappingName,
			},
			Aliases: []string{PatchAlias},
		},
		{
			Namespace: Namespace,
			Definition: annotation.Identity{
				PackagePath: PackagePath,
				Name:        DeleteMappingName,
			},
			Aliases: []string{DeleteAlias},
		},
		{
			Namespace: Namespace,
			Definition: annotation.Identity{
				PackagePath: PackagePath,
				Name:        HeadMappingName,
			},
			Aliases: []string{HeadAlias},
		},
		{
			Namespace: Namespace,
			Definition: annotation.Identity{
				PackagePath: PackagePath,
				Name:        OptionsMappingName,
			},
			Aliases: []string{OptionsAlias},
		},
	}
}
