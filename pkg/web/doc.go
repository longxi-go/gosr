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

// Package web defines interface contracts for server-side HTTP requests,
// responses, headers and exchanges. Request headers are read-only; response
// headers remain writable until the response commits. Framework adapters own
// transport objects and expose them through these contracts without changing
// their request lifetime.
//
// Bind associates one Exchange with a Context for AOP and interceptor use. The
// binding is explicit and revocable; a retained Context does not extend the
// host request or response lifetime.
package web
