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
	"context"
	"go/types"
	"os"
	"path/filepath"
	"testing"

	"github.com/longxi-go/gosr/tools/pkg/packageload"
	"golang.org/x/tools/go/packages"
)

func TestRootOverlayUpdatesImportedTypes(t *testing.T) {
	dir := t.TempDir()
	writePackageFile(t, dir, "go.mod", "module example.org/imported\ngo 1.27.0\n")
	writePackageFile(t, dir, "dep/value.go", "package dep\ntype Value int\nfunc Read() Value { return 1 }\n")
	writePackageFile(t, dir, "root.go", "package imported\nimport \"example.org/imported/dep\"\nvar Value = dep.Read()\n")
	config := isolatedRootConfig(dir, map[string][]byte{
		filepath.Join(dir, "dep", "value.go"): []byte("package dep\ntype Value string\nfunc Read() Value { return \"updated\" }\n"),
	})
	loaded, err := packageload.Load(config, ".")
	if err != nil {
		t.Fatal(err)
	}
	if err := packageload.Errors("root", loaded); err != nil {
		t.Fatal(err)
	}
	actual := loaded[0].Types.Scope().Lookup("Value").Type().Underlying()
	if actual != types.Typ[types.String] {
		t.Fatalf("stale dependency export: %v", actual)
	}
}

func TestRootOverlayFirstGenerationAndInvalidSource(t *testing.T) {
	dir := t.TempDir()
	writePackageFile(t, dir, "go.mod", "module example.org/first\ngo 1.27.0\n")
	writePackageFile(t, dir, "root.go", "package first\nvar Value = Generated\n")
	path := filepath.Join(dir, "generated.go")
	config := isolatedRootConfig(dir, map[string][]byte{path: []byte("package first\nconst Generated = 1\n")})
	loaded, err := packageload.Load(config, ".")
	if err != nil {
		t.Fatal(err)
	}
	if err := packageload.Errors("first", loaded); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("new source written: %v", err)
	}
	config.Overlay[path] = []byte("package first\nvar Generated = Missing\n")
	loaded, err = packageload.Load(config, ".")
	if err != nil {
		t.Fatal(err)
	}
	if err := packageload.Errors("invalid", loaded); err == nil {
		t.Fatal("invalid generated source accepted")
	}
}

func isolatedRootConfig(dir string, overlay map[string][]byte) *packages.Config {
	config := packageload.Config(context.Background(), dir, overlay)
	config.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=", "GOPACKAGESDRIVER=off", "GOTOOLCHAIN=local")
	config.Mode = packageload.RootSyntaxMode
	return config
}

func writePackageFile(t *testing.T, dir, name, source string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
}
