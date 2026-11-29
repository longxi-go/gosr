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

// +annotation:import:alias=meta,path="github.com/longxi-go/gosr/pkg/annotation/meta"
package http

// RequestMapping declares a controller base path or an endpoint. A struct base
// omits method; functions and methods require it. The consuming compiler
// validates path composition and the backend validates its route grammar.
//
// +at:annotation:meta.Definition
// +at:annotation:meta.Target={struct,function,method}
type RequestMapping struct {
	// +at:annotation:meta.Attribute:name=method,optional=true
	Method string
	// +at:annotation:meta.Attribute:name=path
	Path string
}
