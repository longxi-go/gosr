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
	"testing"

	"github.com/longxi-go/gosr/pkg/annotation"
)

func TestIdentityRejectsImportPathForbiddenAndControlRunes(t *testing.T) {
	paths := []string{
		"example.com/defs@v1", "example.com/defs?query", "example.com/defs#fragment",
		"example.com/def\x00s", "example.com/def\x01s", "example.com/def\x1fs",
		"example.com/def\x7fs", "example.com/def\u0085s", "example.com/def\u200bs",
		"example.com/def\ufeffs", "example.com/def\ufffds", "example.com/def\xffs",
	}
	for _, char := range `!"$%&'()*,:;<=>[\]^{|}` + "`" {
		paths = append(paths, "example.com/def"+string(char)+"s")
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			identity := annotation.Identity{
				PackagePath: path,
				Name:        "Schema",
			}
			if err := identity.Validate(); err == nil {
				t.Fatalf("invalid import path %q accepted", path)
			}
		})
	}
}

func TestIdentityAcceptsCanonicalPackageSpellingWithoutURLNormalization(t *testing.T) {
	paths := []string{
		"example.com/defs", "example.com/C++/v2/defs", "example.com/Upper-Case_name~suffix",
		"example.com/中文/defs",
	}
	for _, path := range paths {
		identity := annotation.Identity{
			PackagePath: path,
			Name:        "Schema",
		}
		if err := identity.Validate(); err != nil {
			t.Fatalf("valid canonical Go import path %q rejected: %v", path, err)
		}
	}
}
