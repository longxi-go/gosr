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

package output_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/longxi-go/gosr/pkg/codegen/artifact"
	"github.com/longxi-go/gosr/pkg/codegen/output"
)

func TestCheckSharesPublicationPreflight(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "generated.go")
	set, err := artifact.New(artifact.File{
		Path:    path,
		Content: []byte("generated current"),
	})
	if err != nil {
		t.Fatal(err)
	}
	options := output.Options{
		Owns: owned,
	}
	var stale *output.StaleError
	if err := output.Check(context.Background(), set, options); !errors.As(err, &stale) || stale.Path != path {
		t.Fatalf("missing output: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("check wrote missing file: %v", err)
	}
	if err := output.Commit(context.Background(), set, options); err != nil {
		t.Fatal(err)
	}
	if err := output.Check(context.Background(), set, options); err != nil {
		t.Fatal(err)
	}
	empty, _ := artifact.New()
	if err := output.Check(context.Background(), empty, output.Options{
		Owns:  owned,
		Stale: []string{path},
	}); !errors.As(err, &stale) {
		t.Fatalf("stale file: %v", err)
	}
	link := filepath.Join(dir, "link.go")
	if err := os.Symlink(path, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	linked, _ := artifact.New(artifact.File{
		Path:    link,
		Content: []byte("generated current"),
	})
	if err := output.Check(context.Background(), linked, options); err == nil {
		t.Fatal("check followed identical symlink")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := output.Check(ctx, empty, options); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err := output.Check(context.Background(), nil, options); err == nil {
		t.Fatal("nil set accepted")
	}
}
