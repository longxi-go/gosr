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
	"context"
	"embed"
	"errors"
	"path/filepath"

	core "github.com/longxi-go/gosr/pkg/annotation"
	"github.com/longxi-go/gosr/pkg/codegen/artifact"
	"github.com/longxi-go/gosr/pkg/codegen/generated"
	"github.com/longxi-go/gosr/pkg/codegen/render"
)

const (
	// FileName aggregates unconstrained schemas in one owner package.
	FileName                                      = "zz_annotations.gen.go"
	identityTemplatePath                          = "templates/identity.go.tmpl"
	identityTemplateName                          = "identity"
	goVersionPrefix                               = "go"
	missingOwnerModuleMessage                     = "schema owner requires module Go version metadata"
	typeQualifierSeparator                        = "."
	generator                 generated.Generator = "atctl"
)

//go:embed templates/identity.go.tmpl
var identityTemplates embed.FS

func renderOwners(_ context.Context, s *invocation) error {
	templates, err := render.ParseFS(identityTemplates, nil, identityTemplatePath)
	if err != nil {
		return err
	}
	for _, group := range s.groups {
		if group.pkg.Module == nil || group.pkg.Module.GoVersion == "" {
			return errors.New(missingOwnerModuleMessage)
		}
		view := identityView{
			Header:      generator.Header(),
			Constraint:  group.constraint,
			PackageName: group.pkg.Name,
			PackagePath: group.pkg.PkgPath,
			ImportAlias: group.alias,
			CorePath:    core.PackagePath,
			CorePrefix:  group.alias + typeQualifierSeparator,
			Names:       group.names,
		}
		if group.pkg.PkgPath == core.PackagePath {
			view.ImportAlias = ""
			view.CorePrefix = ""
		}
		source, err := templates.Execute(identityTemplateName, view)
		if err != nil {
			return err
		}
		s.outputs = append(s.outputs, artifact.File{
			Path:      filepath.Clean(group.path),
			Content:   source,
			Kind:      artifact.Go,
			GoVersion: goVersionPrefix + group.pkg.Module.GoVersion,
		})
	}
	return nil
}
