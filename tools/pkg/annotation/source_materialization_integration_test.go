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

package annotation_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/longxi-go/gosr/tools/pkg/annotation/generate"
)

func TestOwnerGenerationThenMaterializationDoesNotExecuteInit(t *testing.T) {
	dir, source := materializationFixture(t)
	path := filepath.Join(dir, "defs", "defs.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	withoutMethod, _, found := strings.Cut(string(data), "func (Audited) Identity()")
	if !found {
		t.Fatal("fixture lacks owner method")
	}
	writeTestFile(t, path, withoutMethod)
	initSource, err := os.ReadFile("testdata/materialization/initialization.go.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(dir, "defs", "initialization.go"), string(initSource))
	marker := filepath.Join(dir, "init-marker")
	t.Setenv("ANNOTATION_INIT_MARKER", marker)
	verifyMaterializedProgram(t, dir, source, "value-receiver Identity()")
	if _, err := generate.Run(context.Background(), generate.Options{
		Dir:   dir,
		Roots: []string{"./defs"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("source compilation executed init: %v", err)
	}
	verifyMaterializedProgram(t, dir, source, "")
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("runtime did not execute fixture init: %v", err)
	}
}

func TestSameNamedSchemasInDifferentPackagesRemainDistinct(t *testing.T) {
	dir, source := materializationFixture(t)
	data, err := os.ReadFile(filepath.Join(dir, "defs", "defs.go"))
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(dir, "other", "defs.go"), strings.Replace(string(data), "default=\"orders\"", "default=\"other\"", 1))
	source = strings.Replace(source, "// +annotation:import:path=\"example.com/source/defs\"", "// +annotation:import:path=\"example.com/source/defs\"\n// +annotation:import:alias=other,path=\"example.com/source/other\"", 1)
	source = strings.Replace(source, "type Service", "// +at:custom:other.Audited\ntype Service", 1)
	writeTestFile(t, filepath.Join(dir, "app.go"), source)
	checks, err := os.ReadFile("testdata/materialization/distinct_test.go.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(dir, "distinct_test.go"), string(checks))
	verifyMaterializedProgram(t, dir, source, "")
}
