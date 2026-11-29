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
	"errors"
	"go/token"
	"path"
	"strings"
	"unicode"
)

const (
	invalidPackageMessage       = "annotation package path must be canonical and nonempty"
	forbiddenImportRunes        = `!"#$%&'()*,:;<=>?@[\]^{|}` + "`\uFFFD"
	invalidNameMessage          = "annotation type name must be a Go identifier"
	invalidTypeReferenceMessage = "type reference requires a source expression or canonical named identity"
)

// Identity compares annotation definitions by the selected package import path
// and declared type name. Source aliases and builtin namespace names never enter
// this identity, preventing duplicate applications through different spellings.
type Identity struct {
	PackagePath string
	Name        string
}

// Validate rejects incomplete or noncanonical identities. Accessibility and
// existence are source-loader concerns, not guesses made by the contracts layer.
func (i Identity) Validate() error {
	if i.PackagePath == "" || path.Clean(i.PackagePath) != i.PackagePath ||
		strings.HasPrefix(i.PackagePath, "/") || strings.HasPrefix(i.PackagePath, "./") ||
		strings.HasPrefix(i.PackagePath, "../") || i.PackagePath == "." || i.PackagePath == ".." ||
		strings.ContainsFunc(i.PackagePath, forbiddenImportRune) {
		return errors.New(invalidPackageMessage)
	}
	if !token.IsIdentifier(i.Name) || i.Name == "_" {
		return errors.New(invalidNameMessage)
	}
	return nil
}

// Import paths retain graphic Unicode spellings permitted by the Go compiler,
// but reject its forbidden punctuation and nongraphic characters. The additional
// @ restriction prevents module-version syntax from becoming a package identity.
func forbiddenImportRune(char rune) bool {
	return !unicode.IsGraphic(char) || unicode.IsSpace(char) || strings.ContainsRune(forbiddenImportRunes, char)
}

// TypeRef marks type intent rather than ordinary text. Expression preserves a
// complete Go type expression, including pointers, composites and instantiations.
// A source compiler resolves it in its declaring file's import scope. PackagePath
// and Name optionally identify the resolved named type; they do not describe a
// composite type's identity or replace semantic Go type checking. A compiler may
// retain its resolved go/types.Type separately without coupling core to a loader.
type TypeRef struct {
	Expression  string
	PackagePath string
	Name        string
}

// Validate checks the portable representation, not whether the expression names
// an accessible Go value type. Tools must establish that semantic guarantee.
func (r TypeRef) Validate() error {
	if r.PackagePath != "" || r.Name != "" {
		return (Identity{
			PackagePath: r.PackagePath,
			Name:        r.Name,
		}).Validate()
	}
	if strings.TrimSpace(r.Expression) == "" {
		return errors.New(invalidTypeReferenceMessage)
	}
	return nil
}
