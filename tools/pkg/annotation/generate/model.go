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

package generate

import (
	"go/ast"
	"go/token"

	core "github.com/longxi-go/gosr/pkg/annotation"
	"github.com/longxi-go/gosr/pkg/codegen/artifact"
	"golang.org/x/tools/go/packages"
)

type invocation struct {
	options  Options
	packages []*packages.Package
	owners   []owner
	groups   []*ownerGroup
	overlay  map[string][]byte
	stale    []string
	outputs  []artifact.File
	report   Report
}

type owner struct {
	identity core.Identity
	position token.Position
}

type ownerGroup struct {
	pkg        *packages.Package
	dir        string
	constraint string
	names      []string
	path       string
	alias      string
}

type sourceFile struct {
	path    string
	ast     *ast.File
	fset    *token.FileSet
	content []byte
}

type identityView struct {
	Header      string
	Constraint  string
	PackageName string
	PackagePath string
	ImportAlias string
	CorePath    string
	CorePrefix  string
	Names       []string
}
