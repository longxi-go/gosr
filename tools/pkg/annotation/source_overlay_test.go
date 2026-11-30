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
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	core "github.com/longxi-go/gosr/pkg/annotation"
	"github.com/longxi-go/gosr/tools/pkg/annotation"
)

func TestSourceOverlayAliasesRetainCompiledBytes(t *testing.T) {
	for _, kind := range []string{"unclean", "symlink", "symlink-directory", "hardlink"} {
		t.Run(kind, func(t *testing.T) {
			dir := sourceFixture(t)
			original := filepath.Join(dir, "defs", "defs.go")
			content, err := os.ReadFile(original)
			if err != nil {
				t.Fatal(err)
			}
			replacement := bytes.ReplaceAll(content, []byte("default=false"), []byte("default=true"))
			key := filepath.Join(dir, "view", "defs.go")
			if err := os.Mkdir(filepath.Dir(key), 0o755); err != nil {
				t.Fatal(err)
			}
			switch kind {
			case "unclean":
				separator := string(filepath.Separator)
				key = filepath.Join(dir, "defs") + separator + ".." + separator + "defs" + separator + "defs.go"
			case "symlink":
				if err := os.Symlink(original, key); err != nil {
					t.Skipf("symbolic links unavailable: %v", err)
				}
			case "symlink-directory":
				link := filepath.Join(dir, "linked")
				if err := os.Symlink(filepath.Dir(original), link); err != nil {
					t.Skipf("symbolic links unavailable: %v", err)
				}
				key = filepath.Join(link, "defs.go")
			case "hardlink":
				if err := os.Link(original, key); err != nil {
					t.Skipf("hard links unavailable: %v", err)
				}
			}
			compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
				Dir:     dir,
				Overlay: map[string][]byte{key: replacement},
			})
			if err != nil {
				t.Fatal(err)
			}
			for range 2 {
				scope := compiler.Scope()
				file, comments := parseSource(t, scope, dir, "package app\n// +at:annotation:example.com/source/defs.Audited:label=x\ntype App struct{}\n")
				usages, err := file.Parse(comments, core.StructTarget)
				if err != nil {
					t.Fatal(err)
				}
				value, _ := usages[0].Attributes[4].Value.Scalar()
				if value != "true" {
					t.Fatalf("overlay default = %s, want true", value)
				}
				found := false
				for _, dependency := range scope.Dependencies() {
					if dependency.Path == original {
						found = true
						if !bytes.Equal(dependency.Content, replacement) {
							t.Fatal("source fingerprint retained disk bytes instead of compiled overlay")
						}
					}
				}
				if !found {
					t.Fatal("overlay schema source not retained")
				}
			}
		})
	}
}
