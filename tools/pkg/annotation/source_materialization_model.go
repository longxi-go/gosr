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
	core "github.com/longxi-go/gosr/pkg/annotation"
	"github.com/longxi-go/gosr/pkg/codegen/imports"
)

// MaterializeOptions selects validated occurrences and the namespace of one
// generated file. Emitted positions use package-path/filename identities so
// outputs remain reproducible across checkouts. Imports is shared with the
// caller's other emitted declarations and is extended during materialization.
type MaterializeOptions struct {
	Usages      []core.Usage
	PackagePath string
	// ReaderPrefix must be an identifier reserved by the caller for all emitted
	// numbered readers and their Usage companions.
	ReaderPrefix string
	Imports      *imports.Set
}

// Materialization contains Go declaration fragments and ordered NewRecord
// expressions. The caller owns file assembly, formatting, overlay validation and
// persistence. No application code executes while these fragments are produced.
type Materialization struct {
	Declarations []string
	Records      []string
}

type materializedField struct {
	Name  string
	Value string
}

type numericInitializer struct {
	Name        string
	Constructor string
	Literal     string
}

type materializedAttribute struct {
	Name     string
	Value    string
	Present  bool
	Origin   string
	Position string
}

type materializedView struct {
	Sources      []string
	PositionType string
	Core         string
	Reader       string
	UsageReader  string
	Type         string
	Fields       []materializedField
	Definition   string
	Target       string
	Attributes   []materializedAttribute
	Position     string
	Numbers      []numericInitializer
}
