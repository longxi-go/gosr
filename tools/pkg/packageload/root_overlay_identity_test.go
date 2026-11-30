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

package packageload_test

import (
	"go/types"
	"os"
	"path/filepath"
	"testing"

	"github.com/longxi-go/gosr/tools/pkg/packageload"
	"golang.org/x/tools/go/packages"
)

func TestRootOverlayPreservesFileIdentity(t *testing.T) {
	for _, kind := range []string{"unclean-root", "symlink", "symlink-directory", "hardlink"} {
		t.Run(kind, func(t *testing.T) {
			dir := t.TempDir()
			writePackageFile(t, dir, "go.mod", "module example.org/identity\ngo 1.27.0\n")
			writePackageFile(t, dir, "dep/value.go", "package dep\ntype Value int\nfunc Read() Value { return 1 }\n")
			writePackageFile(t, dir, "root.go", "package identity\nimport \"example.org/identity/dep\"\nvar Value = dep.Read()\n")
			original := filepath.Join(dir, "dep", "value.go")
			replacement := "package dep\ntype Value string\nfunc Read() Value { return \"updated\" }\n"
			key := filepath.Join(dir, "view", "value.go")
			if err := os.Mkdir(filepath.Dir(key), 0o755); err != nil {
				t.Fatal(err)
			}
			switch kind {
			case "unclean-root":
				separator := string(filepath.Separator)
				key = filepath.Join(dir, "dep") + separator + ".." + separator + "root.go"
				replacement = "package identity\nvar Value = \"updated\"\n"
			case "symlink":
				if err := os.Symlink(original, key); err != nil {
					t.Skipf("symbolic links unavailable: %v", err)
				}
			case "symlink-directory":
				link := filepath.Join(dir, "linked")
				if err := os.Symlink(filepath.Dir(original), link); err != nil {
					t.Skipf("symbolic links unavailable: %v", err)
				}
				key = filepath.Join(link, "value.go")
			case "hardlink":
				if err := os.Link(original, key); err != nil {
					t.Skipf("hard links unavailable: %v", err)
				}
			}
			config := isolatedRootConfig(dir, map[string][]byte{key: []byte(replacement)})
			standard, err := packages.Load(config, ".")
			assertOverlayString(t, standard, err)
			loaded, err := packageload.Load(config, ".")
			assertOverlayString(t, loaded, err)
		})
	}
}

func TestRootOverlayUnreadableOriginal(t *testing.T) {
	dir := t.TempDir()
	writePackageFile(t, dir, "go.mod", "module example.org/unreadable\ngo 1.27.0\n")
	writePackageFile(t, dir, "root.go", "package unreadable\nvar Value = 1\n")
	path := filepath.Join(dir, "root.go")
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(path, 0o600); err != nil {
			t.Error(err)
		}
	})
	if _, err := os.ReadFile(path); err == nil {
		t.Skip("test user can read files without permission bits")
	}
	config := isolatedRootConfig(dir, map[string][]byte{
		path: []byte("package unreadable\nvar Value = \"updated\"\n"),
	})
	standard, err := packages.Load(config, ".")
	assertOverlayString(t, standard, err)
	loaded, err := packageload.Load(config, ".")
	assertOverlayString(t, loaded, err)
}

func assertOverlayString(t *testing.T, loaded []*packages.Package, loadErr error) {
	t.Helper()
	if loadErr != nil {
		t.Fatal(loadErr)
	}
	if err := packageload.Errors("identity", loaded); err != nil {
		t.Fatal(err)
	}
	actual := loaded[0].Types.Scope().Lookup("Value").Type().Underlying()
	if actual != types.Typ[types.String] {
		t.Fatalf("overlay file identity lost: got %v, want string", actual)
	}
}
