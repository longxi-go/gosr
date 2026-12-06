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
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	core "github.com/longxi-go/gosr/pkg/annotation"
	"golang.org/x/tools/go/packages"
)

func TestCoreOwnerUsesLocalIdentityWithoutSelfImport(t *testing.T) {
	dir := t.TempDir()
	state := &invocation{
		groups: []*ownerGroup{
			{
				pkg: &packages.Package{
					Name:    "annotation",
					PkgPath: core.PackagePath,
					Module: &packages.Module{
						GoVersion: "1.27.0",
					},
				},
				alias: ownerImportAlias,
				names: []string{"Audited"},
				path:  filepath.Join(dir, FileName),
			},
		},
	}
	if err := renderOwners(context.Background(), state); err != nil {
		t.Fatal(err)
	}
	fixture, err := os.ReadFile("testdata/core-owner/schema.go.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	declarations := filepath.Join(dir, "schema.go")
	if err := os.WriteFile(declarations, fixture, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(state.outputs[0].Path, state.outputs[0].Content, 0o600); err != nil {
		t.Fatal(err)
	}
	command := exec.Command("go", "test", declarations, state.outputs[0].Path)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("core owner cannot use its own Identity: %v\n%s", err, output)
	}
}
