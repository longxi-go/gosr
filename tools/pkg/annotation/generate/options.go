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

// Options selects owner packages with standard Go module, workspace and build
// semantics. Dependencies remain read-only; Check validates without writing.
type Options struct {
	Dir        string
	Roots      []string
	Env        []string
	BuildFlags []string
	Overlay    map[string][]byte
	Check      bool
}

// Report lists desired generated owner files and explicitly removed stale files.
// Paths are absolute; unchanged desired files remain in Files.
type Report struct {
	Files   []string
	Removed []string
}
