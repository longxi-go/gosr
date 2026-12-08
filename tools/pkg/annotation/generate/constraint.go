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
	"crypto/sha256"
	"fmt"
	"go/build/constraint"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/longxi-go/gosr/tools/pkg/packageload"
)

const (
	buildLinePrefix       = "//go:build "
	legacyBuildLinePrefix = "// +build "
	goSourceSuffix        = ".go"
	constraintAndFormat   = "(%s) && (%s)"
	constrainedFileFormat = "zz_annotations.%x.gen.go"
	constraintDigestBytes = 8
	cgoImportPath         = "C"
	cgoBuildTag           = "cgo"
	constraintNotFormat   = "!(%s)"
)

func sourceConstraint(file sourceFile) (string, error) {
	// 1. Prefer go:build; combine legacy lines only when no modern line exists.
	var explicit constraint.Expr
	var legacy constraint.Expr
	for _, group := range file.ast.Comments {
		if group.Pos() > file.ast.Package {
			break
		}
		for _, comment := range group.List {
			line := comment.Text
			if !strings.HasPrefix(line, buildLinePrefix) && !strings.HasPrefix(line, legacyBuildLinePrefix) {
				continue
			}
			parsed, err := constraint.Parse(line)
			if err != nil {
				return "", err
			}
			if strings.HasPrefix(line, buildLinePrefix) {
				explicit = parsed
			} else if legacy == nil {
				legacy = parsed
			} else {
				legacy = &constraint.AndExpr{
					X: legacy,
					Y: parsed,
				}
			}
		}
	}
	if explicit == nil {
		explicit = legacy
	}
	value := ""
	if explicit != nil {
		value = explicit.String()
	}
	// 2. Preserve implicit filename and cgo constraints when the generated
	// method moves into a filename without those original selectors.
	var implicit []string
	if filename := packageload.FilenameConstraint(filepath.Base(file.path)); filename != "" {
		implicit = append(implicit, filename)
	}
	for _, spec := range file.ast.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return "", err
		}
		if path == cgoImportPath {
			implicit = append(implicit, cgoBuildTag)
		}
	}
	for _, suffix := range implicit {
		if value == "" {
			value = suffix
		} else {
			value = fmt.Sprintf(constraintAndFormat, value, suffix)
		}
	}
	return value, nil
}

func outputName(expression string) string {
	if expression == "" {
		return FileName
	}
	digest := sha256.Sum256([]byte(expression))
	return fmt.Sprintf(constrainedFileFormat, digest[:constraintDigestBytes])
}
