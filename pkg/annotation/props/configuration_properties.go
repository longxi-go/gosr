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
package props

// ConfigurationPropertiesName owns the canonical source schema name.
const ConfigurationPropertiesName = "ConfigurationProperties"

// ConfigurationProperties requests generated binding for a named, nongeneric
// struct. Prefix is required by presence, not by nonempty validation: an explicit
// empty string means root binding. The declaration does not load an Environment,
// construct the value or register a Bean; those steps remain explicit in callers.
//
// +at:annotation:meta.Definition
// +at:annotation:meta.Target={struct}
type ConfigurationProperties struct {
	// +at:annotation:meta.Attribute:name=prefix
	Prefix string
}
