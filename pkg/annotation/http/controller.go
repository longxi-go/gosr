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

// +annotation:import:alias=meta,path="github.com/longxi-go/gosr/pkg/annotation/meta"
package http

// Controller requests managed allocation and field injection for a struct. Its
// optional name and aliases share Bean identity rules; only singleton and request
// scopes are valid. Registration contributes definitions without constructing the
// controller during package initialization.
//
// +at:annotation:meta.Definition
// +at:annotation:meta.Target={struct}
type Controller struct {
	// +at:annotation:meta.Attribute:name=name,optional=true
	Name string
	// +at:annotation:meta.Attribute:name=aliases,optional=true
	Aliases []string
}
