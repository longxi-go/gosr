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
	"fmt"

	"github.com/longxi-go/gosr/pkg/annotation"
)

func ExampleUsage() {
	usage := annotation.Usage{
		Definition: annotation.Identity{
			PackagePath: "example.com/defs",
			Name:        "Feature",
		},
		Target: annotation.StructTarget,
		Attributes: []annotation.AttributeValue{
			{
				Name:    "enabled",
				Value:   annotation.Bool(false),
				Present: true,
				Origin:  annotation.SuppliedOrigin,
			},
		},
	}
	// Presence is independent of truth: explicitly false is not an omitted value.
	enabled := usage.Attributes[0]
	value, _ := enabled.Value.Scalar()
	fmt.Println(enabled.Present, enabled.Origin == annotation.SuppliedOrigin, value)
	// Output: true true false
}

type feature struct {
	Enabled bool
}

func (feature) Identity() annotation.Identity {
	return annotation.Identity{
		PackagePath: "example.com/defs",
		Name:        "Feature",
	}
}

func readFeature() feature {
	return feature{
		Enabled: false,
	}
}

func ExampleFind() {
	usage := annotation.Usage{
		Definition: feature{}.Identity(),
		Target:     annotation.StructTarget,
	}
	metadata, err := annotation.NewMetadata(annotation.NewRecord(usage, readFeature))
	if err != nil {
		panic(err)
	}
	value := annotation.Find[feature](metadata)
	fmt.Println(value.IsSome(), value.Unwrap().Enabled)
	fmt.Println(annotation.Find[*feature](metadata).Unwrap().Enabled)
	// Output:
	// true false
	// false
}
