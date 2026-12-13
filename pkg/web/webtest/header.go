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

package webtest

import "github.com/longxi-go/gosr/pkg/web"

type headerView struct {
	store *headerStore
	write func() error
}

var _ web.Header = headerView{}

func (h headerView) Get(name string) string {
	return h.store.get(name)
}

func (h headerView) Values(name string) []string {
	return h.store.valuesFor(name)
}

func (h headerView) Names() []string {
	return h.store.names()
}

func (h headerView) Set(name, value string) error {
	if err := h.write(); err != nil {
		return err
	}
	return h.store.set(name, value)
}

func (h headerView) Add(name, value string) error {
	if err := h.write(); err != nil {
		return err
	}
	return h.store.add(name, value)
}

func (h headerView) Delete(name string) error {
	if err := h.write(); err != nil {
		return err
	}
	return h.store.delete(name)
}
