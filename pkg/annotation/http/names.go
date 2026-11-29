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

// Canonical schema names keep source decoding and transport lowering aligned
// without making application-level annotation aliases part of the protocol.
const (
	ControllerName     = "Controller"
	RequestMappingName = "RequestMapping"
	GetMappingName     = "GetMapping"
	PostMappingName    = "PostMapping"
	PutMappingName     = "PutMapping"
	PatchMappingName   = "PatchMapping"
	DeleteMappingName  = "DeleteMapping"
	HeadMappingName    = "HeadMapping"
	OptionsMappingName = "OptionsMapping"
)

// MethodAttribute and PathAttribute identify RequestMapping properties after
// the source compiler has validated their values and explicit presence.
const (
	MethodAttribute = "method"
	PathAttribute   = "path"
)

// Namespace separates portable HTTP declarations from container annotations.
const Namespace = "http"

// Builtin aliases are source spellings, not additional annotation definitions.
const (
	RequestAlias = "Request"
	GetAlias     = "Get"
	PostAlias    = "Post"
	PutAlias     = "Put"
	PatchAlias   = "Patch"
	DeleteAlias  = "Delete"
	HeadAlias    = "Head"
	OptionsAlias = "Options"
)
