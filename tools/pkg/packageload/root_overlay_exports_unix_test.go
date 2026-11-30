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

//go:build unix

package packageload_test

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/longxi-go/gosr/tools/pkg/packageload"
)

func TestRootOverlayUsesDependencyExportData(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	write := func(name, source string) {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.org/load\ngo 1.27.0\n")
	write("dep/dep.go", "package dep\ntype Value int\nfunc Read() Value { return 1 }\n")
	write("root.go", "package load\nimport \"example.org/load/dep\"\nvar Value = dep.Read()\n")
	write("generated.go", "package load\n")
	added := filepath.Join(dir, "generated.go")
	config := packageload.Config(context.Background(), dir, map[string][]byte{
		added: []byte("package load\nvar Generated = Value\n"),
	})
	config.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=", "GOPACKAGESDRIVER=off", "GOTOOLCHAIN=local")
	config.Mode = packageload.RootSyntaxMode
	var lock sync.Mutex
	parsed := make(map[string]bool)
	config.ParseFile = func(fset *token.FileSet, filename string, source []byte) (*ast.File, error) {
		lock.Lock()
		parsed[filename] = true
		lock.Unlock()
		return parser.ParseFile(fset, filename, source, parser.ParseComments)
	}
	loaded, err := packageload.Load(config, ".")
	if err != nil {
		t.Fatal(err)
	}
	if err := packageload.Errors("root", loaded); err != nil {
		t.Fatal(err)
	}
	if !parsed[added] || loaded[0].Types.Scope().Lookup("Generated") == nil {
		t.Fatal("new overlay file was not checked")
	}
	if parsed[filepath.Join(dir, "dep", "dep.go")] {
		t.Fatal("ordinary dependency source parsed despite valid export data")
	}
	original, err := os.ReadFile(added)
	if err != nil || string(original) != "package load\n" {
		t.Fatalf("overlay wrote source: %s %v", original, err)
	}
}
