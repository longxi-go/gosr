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

package aop

import (
	"context"
	"slices"
)

// BindingDescriptor describes a selected binding without granting invocation or
// target access. Order and Priority describe one complete ordering source.
type BindingDescriptor struct {
	ID, BeanID, Group string
	Order             int
	Priority          bool
}

// Assembly is a detached method-plan description. Before processors receive its
// unsorted bindings; after processors receive the same bindings in final order.
// Neither phase may install an invoker or alter static Pointcut selection.
type Assembly struct {
	signature Signature
	bindings  []BindingDescriptor
}

// NewAssembly copies framework metadata; constructing a view grants no execution rights.
// signature identifies the selected logical method. bindings preserves the
// supplied phase order; constructing the view does not sort or activate them.
func NewAssembly(signature Signature, bindings []BindingDescriptor) Assembly {
	return Assembly{
		signature: signature,
		bindings:  slices.Clone(bindings),
	}
}

// Signature identifies the method whose plan is being assembled.
func (a Assembly) Signature() Signature {
	return a.signature
}

// Bindings returns a detached view; modifications cannot alter the method plan.
func (a Assembly) Bindings() []BindingDescriptor {
	return slices.Clone(a.bindings)
}

// BeforeAssemblyProcessor validates a selected plan before common sorting and
// freezing. Failure prevents publication; no after callback is owed on failure.
type BeforeAssemblyProcessor interface {
	BeforeAssembly(context.Context, Assembly) error
}

// AfterAssemblyProcessor validates or records the immutable final plan before
// publication. This is an assembly extension, not a per-call completion callback.
type AfterAssemblyProcessor interface {
	AfterAssembly(context.Context, Assembly) error
}
