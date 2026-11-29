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

// Package props defines portable configuration binding intent. A declaration
// requests binder generation for a named struct at an explicit property prefix;
// an explicitly empty prefix selects the root. Presence is retained in source
// usages, so omitted prefix and supplied empty prefix are different inputs.
//
// This package does not select a loader, codec, source provider or runtime. It
// does not bind or register a Bean automatically. Consumers retain their explicit
// binding APIs and existing field property/default/required tag conventions.
package props

const (
	// Namespace binds portable configuration annotation shorthand.
	Namespace = "props"
	// PackagePath owns canonical configuration annotation identities.
	PackagePath = "github.com/longxi-go/gosr/pkg/annotation/props"
)
