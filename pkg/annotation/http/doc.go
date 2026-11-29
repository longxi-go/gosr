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

// Package http declares source annotations for HTTP controllers and request
// mappings. Definitions specify attributes and declaration targets without
// importing a web framework or performing runtime route registration.
//
// The standard source compiler registers these schemas in the http namespace.
// Request and the HTTP verb names are explicit shorthand for their Mapping
// definitions. Compilers interpret controller ownership and route composition;
// backend adapters validate native handler signatures and install routes.
package http

// PackagePath identifies HTTP schemas independently of reference spellings.
const PackagePath = "github.com/longxi-go/gosr/pkg/annotation/http"
