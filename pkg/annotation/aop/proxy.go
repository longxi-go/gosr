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
package aop

import "github.com/longxi-go/gosr/pkg/annotation"

const (
	// ProxyName identifies the per-Bean proxy policy schema.
	ProxyName = "Proxy"
	// FullMetadata requires statically associated implementation metadata.
	FullMetadata MetadataMode = "full"
	// InterfaceMetadata explicitly limits selection to exposed interfaces.
	InterfaceMetadata MetadataMode = "interface"
)

// MetadataMode distinguishes explicit interface-only policy from missing source.
type MetadataMode string

// Proxy controls a particular Bean boundary. Enabling wrapping of third-party
// implementations requires an explicit declaration. Implementations enumerates
// permitted concrete factory results when the declared result is an interface;
// interface-only metadata cannot be combined with that enumeration.
//
// +at:annotation:meta.Definition
// +at:annotation:meta.Target={function,struct}
type Proxy struct {
	// +at:annotation:meta.Attribute:name=enabled,default=true
	Enabled bool

	// +at:annotation:meta.Attribute:name=metadata,default=full
	Metadata MetadataMode

	// +at:annotation:meta.Attribute:name=implementations,optional=true
	Implementations []annotation.TypeRef
}
