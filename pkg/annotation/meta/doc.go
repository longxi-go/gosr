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

// Package meta defines the minimal source annotations used to declare schemas.
// A schema is a named, nongeneric struct marked Definition. Its explicit Target
// describes semantic declaration sites, its fields use Attribute to declare
// external names and omission policies, and Repeatable permits repeated uses.
// Embedding does not inherit attributes or metadata. The Go field type supplies
// each property's value type; the metadata never duplicates that type as text.
//
// A source compiler bootstraps these four definitions and must agree with their
// public source declarations. This package contains no parser, registry or runtime
// behavior. File-local annotation imports resolve comment references; ordinary
// Go imports still resolve actual field types. Default stores static source
// literal syntax that tools check against the described field's Go type.
package meta

const (
	// Namespace groups the four core meta annotation bindings.
	Namespace = "annotation"
	// PackagePath owns their canonical type identities independently of aliases.
	PackagePath = "github.com/longxi-go/gosr/pkg/annotation/meta"
)
