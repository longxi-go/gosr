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

package generate_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/longxi-go/gosr/tools/pkg/annotation/generate"
)

func TestCanceledGenerationDoesNotPublish(t *testing.T) {
	dir := fixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := generate.Run(ctx, generate.Options{
		Dir: dir,
	}); !errors.Is(err, context.Canceled) {
		t.Fatalf("lost cancellation: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, generate.FileName)); !os.IsNotExist(err) {
		t.Fatalf("canceled operation wrote output: %v", err)
	}
}

func TestIdentityFieldConflictReportsItsSourcePosition(t *testing.T) {
	dir := fixture(t)
	path := filepath.Join(dir, "defs.go")
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, path, bytes.Replace(source, []byte("Value string"), []byte("Identity string"), 1))
	_, err = generate.Run(context.Background(), generate.Options{
		Dir: dir,
	})
	if err == nil || !strings.Contains(err.Error(), "defs.go:9:2: schema Identity is a field") {
		t.Fatalf("field diagnostic lacks declaration position: %v", err)
	}
}

func TestPlatformOwnerFilesRemainBuildableAcrossSelections(t *testing.T) {
	dir := fixture(t)
	path := filepath.Join(dir, "defs.go")
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	other := "windows"
	if runtime.GOOS == other {
		other = "linux"
	}
	writeFile(t, filepath.Join(dir, "defs_"+runtime.GOOS+".go"), source)
	writeFile(t, filepath.Join(dir, "defs_"+other+".go"), bytes.ReplaceAll(source, []byte("Audited"), []byte("Foreign")))
	first, err := generate.Run(context.Background(), generate.Options{
		Dir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	env := append(os.Environ(), "GOOS="+other, "CGO_ENABLED=0")
	second, err := generate.Run(context.Background(), generate.Options{
		Dir: dir,
		Env: env,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Files) != 1 || len(second.Files) != 1 || first.Files[0] == second.Files[0] {
		t.Fatalf("platform groups merged: %#v / %#v", first, second)
	}
	for _, selection := range [][]string{os.Environ(), env} {
		command := exec.Command("go", "build", "./...")
		command.Dir, command.Env = dir, selection
		if data, err := command.CombinedOutput(); err != nil {
			t.Fatalf("platform build failed: %v\n%s", err, data)
		}
	}
}

func checkProgram(t *testing.T, dir string, args ...string) {
	t.Helper()
	command := exec.Command("go", append([]string{"test"}, args...)...)
	command.Dir = dir
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("program failed: %v\n%s", err, output)
	}
}

func TestConditionalManualMethodPreservesBothBuilds(t *testing.T) {
	dir := fixture(t)
	manual, err := os.ReadFile("testdata/conditional/manual.go.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "manual.go"), manual)
	options := generate.Options{
		Dir: dir,
	}
	for _, flags := range [][]string{
		nil,
		{
			"-tags=custom",
		},
		nil,
	} {
		options.BuildFlags = flags
		if _, err := generate.Run(context.Background(), options); err != nil {
			t.Fatal(err)
		}
		checkProgram(t, dir, "./...")
		checkProgram(t, dir, "-tags=custom", "./...")
	}
}

func TestOwnerImportAvoidsPackageDeclarations(t *testing.T) {
	dir := fixture(t)
	path := filepath.Join(dir, "defs.go")
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	aliased := strings.ReplaceAll(string(original), "annotation.", "core.")
	aliased = strings.Replace(aliased, "import \"", "import core \"", 1)
	writeFile(t, path, []byte(aliased))
	writeFile(t, filepath.Join(dir, "names.go"), []byte("package audit\nvar annotation, gosrannotation, gosrannotation1 int\n"))
	if _, err := generate.Run(context.Background(), generate.Options{
		Dir: dir,
	}); err != nil {
		t.Fatal(err)
	}
	checkProgram(t, dir, "./...")
}

func TestOwnerRegeneratesAfterPackageRename(t *testing.T) {
	dir := fixture(t)
	options := generate.Options{
		Dir: dir,
	}
	if _, err := generate.Run(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "defs.go")
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, path, bytes.Replace(source, []byte("package audit"), []byte("package renamed"), 1))
	if _, err := generate.Run(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	checkProgram(t, dir, "./...")
	writeFile(t, filepath.Join(dir, "conflict.go"), []byte("package conflicting\n"))
	if _, err := generate.Run(context.Background(), options); err == nil {
		t.Fatal("conflicting handwritten package accepted")
	}
}

func TestOwnerCheckRejectsIdenticalSymlink(t *testing.T) {
	dir := fixture(t)
	options := generate.Options{
		Dir: dir,
	}
	if _, err := generate.Run(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, generate.FileName)
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "owned.go")
	writeFile(t, target, source)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	options.Check = true
	if _, err := generate.Run(context.Background(), options); err == nil || !strings.Contains(err.Error(), "regular") {
		t.Fatalf("symlink accepted: %v", err)
	}
}

func TestCgoDiscoveryAndOwnerConstraints(t *testing.T) {
	command := exec.Command("go", "env", "CGO_ENABLED")
	data, err := command.Output()
	if err != nil || strings.TrimSpace(string(data)) != "1" {
		t.Skip("requires a native cgo toolchain")
	}
	for _, ownerCgo := range []bool{false, true} {
		t.Run(map[bool]string{false: "unrelated", true: "schema"}[ownerCgo], func(t *testing.T) {
			dir := fixture(t)
			if ownerCgo {
				path := filepath.Join(dir, "defs.go")
				source, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, path, bytes.Replace(source, []byte("package audit\n"), []byte("package audit\nimport \"C\"\n"), 1))
				writeFile(t, filepath.Join(dir, "base.go"), []byte("package audit\n"))
			} else {
				writeFile(t, filepath.Join(dir, "cgo.go"), []byte("package audit\nimport \"C\"\n"))
			}
			if _, err := generate.Run(context.Background(), generate.Options{
				Dir: dir,
			}); err != nil {
				t.Fatal(err)
			}
			checkProgram(t, dir, "./...")
			t.Setenv("CGO_ENABLED", "0")
			checkProgram(t, dir, "./...")
		})
	}
}

func TestOwnerGenerationThroughLinkedWorkingDirectory(t *testing.T) {
	dir := fixture(t)
	alias := filepath.Join(t.TempDir(), "owner")
	if err := os.Symlink(dir, alias); err != nil {
		t.Skipf("directory symlinks unavailable: %v", err)
	}
	source, err := os.ReadFile(filepath.Join(dir, "defs.go"))
	if err != nil {
		t.Fatal(err)
	}
	source = bytes.Replace(source, []byte("type Audited struct"), []byte("type Traced struct"), 1)
	source = bytes.ReplaceAll(source, []byte("Find[Audited]"), []byte("Find[Traced]"))
	options := generate.Options{
		Dir: alias,
		Overlay: map[string][]byte{
			filepath.Join(alias, "defs.go"): source,
		},
	}
	if _, err := generate.Run(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	owner, err := os.ReadFile(filepath.Join(dir, generate.FileName))
	if err != nil || !bytes.Contains(owner, []byte("func (Traced) Identity()")) {
		t.Fatalf("linked owner did not preserve overlay: %s, %v", owner, err)
	}
	options.Check = true
	if _, err := generate.Run(context.Background(), options); err != nil {
		t.Fatal(err)
	}
}
