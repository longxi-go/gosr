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

package ioc_test

import (
	"testing"

	"github.com/longxi-go/gosr/pkg/annotation"
	"github.com/longxi-go/gosr/pkg/annotation/ioc"
)

func TestRuntimeIdentitiesMatchBuiltinCatalog(t *testing.T) {
	cases := []struct {
		value annotation.Annotation
		name  string
	}{
		{
			value: ioc.Bean{},
			name:  ioc.BeanName,
		},
		{
			value: ioc.Component{},
			name:  ioc.ComponentName,
		},
		{
			value: ioc.ConditionalOnBean{},
			name:  ioc.ConditionalOnBeanName,
		},
		{
			value: ioc.ConditionalOnMissingBean{},
			name:  ioc.ConditionalOnMissingBeanName,
		},
		{
			value: ioc.ConditionalOnProperty{},
			name:  ioc.ConditionalOnPropertyName,
		},
		{
			value: ioc.DependsOn{},
			name:  ioc.DependsOnName,
		},
		{
			value: ioc.Expose{},
			name:  ioc.ExposeName,
		},
		{
			value: ioc.Inject{},
			name:  ioc.InjectName,
		},
		{
			value: ioc.Lazy{},
			name:  ioc.LazyName,
		},
		{
			value: ioc.Listen{},
			name:  ioc.ListenName,
		},
		{
			value: ioc.Listener{},
			name:  ioc.ListenerName,
		},
		{
			value: ioc.Order{},
			name:  ioc.OrderName,
		},
		{
			value: ioc.Param{},
			name:  ioc.ParamName,
		},
		{
			value: ioc.Primary{},
			name:  ioc.PrimaryName,
		},
		{
			value: ioc.Profile{},
			name:  ioc.ProfileName,
		},
		{
			value: ioc.Qualifier{},
			name:  ioc.QualifierName,
		},
		{
			value: ioc.Scope{},
			name:  ioc.ScopeName,
		},
	}
	catalog := ioc.Builtins()
	for _, test := range cases {
		identity := test.value.Identity()
		if identity.PackagePath != ioc.PackagePath || identity.Name != test.name {
			t.Fatalf("wrong runtime identity: %#v", identity)
		}
		found := false
		for _, binding := range catalog {
			if binding.Definition == identity {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("runtime type missing from builtin catalog: %#v", identity)
		}
	}
}
