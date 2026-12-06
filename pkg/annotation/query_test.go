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
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/longxi-go/gosr/pkg/annotation"
)

type audited struct {
	Enabled bool
	Labels  []string
}

// Identity must never be executed to infer the query's type or record identity.
func (audited) Identity() annotation.Identity {
	panic("Identity was executed")
}

type otherAnnotation struct{}

func (otherAnnotation) Identity() annotation.Identity {
	panic("Identity was executed")
}

func auditUsage() annotation.Usage {
	return annotation.Usage{
		Definition: annotation.Identity{
			PackagePath: "example.com/audit",
			Name:        "Audited",
		},
		Target: annotation.MethodTarget,
		Attributes: []annotation.AttributeValue{
			{
				Name:    "enabled",
				Value:   annotation.Bool(false),
				Present: true,
				Origin:  annotation.SuppliedOrigin,
			},
		},
	}
}

func readAudit() audited {
	return audited{
		Labels: []string{"orders"},
	}
}

func metadataFor(t *testing.T, records ...annotation.Record) annotation.MetadataContext {
	t.Helper()
	metadata, err := annotation.NewMetadata(records...)
	if err != nil {
		t.Fatal(err)
	}
	return metadata
}

func TestExactValueAndPointerQueriesShareOccurrence(t *testing.T) {
	usage := auditUsage()
	metadata := metadataFor(t, annotation.NewRecord(usage, readAudit))
	value := annotation.Find[audited](metadata)
	pointer := annotation.Find[*audited](metadata)
	if !metadata.Has(usage.Definition) || !value.IsSome() || !pointer.IsSome() {
		t.Fatal("annotation occurrence was lost")
	}
	if pointer.Unwrap() == nil || value.Unwrap().Enabled || pointer.Unwrap().Enabled {
		t.Fatal("explicit false must produce a present annotation")
	}
	if annotation.Find[otherAnnotation](metadata).IsSome() || annotation.Find[annotation.Annotation](metadata).IsSome() {
		t.Fatal("query matched an unrelated or assignable interface type")
	}
	var empty annotation.MetadataContext
	if annotation.Find[audited](empty).IsSome() || len(annotation.FindAll[audited](empty)) != 0 {
		t.Fatal("zero metadata must be empty")
	}
}

func TestRepeatableQueryPreservesOrderAndRejectsAmbiguity(t *testing.T) {
	reads := 0
	first := func() audited {
		reads++
		return audited{
			Labels: []string{"first"},
		}
	}
	second := func() audited {
		reads++
		return audited{
			Labels: []string{"second"},
		}
	}
	metadata := metadataFor(t, annotation.NewRecord(auditUsage(), first), annotation.NewRecord(auditUsage(), second))
	values := annotation.FindAll[audited](metadata)
	if len(values) != 2 || values[0].Labels[0] != "first" || values[1].Labels[0] != "second" {
		t.Fatalf("unexpected ordered values: %#v", values)
	}
	reads = 0
	defer func() {
		failure, ok := recover().(*annotation.Error)
		if !ok || failure.Code != annotation.AmbiguousQuery {
			t.Fatalf("unexpected ambiguity panic: %#v", failure)
		}
		if reads != 0 {
			t.Fatal("ambiguous query executed a reader")
		}
	}()
	annotation.Find[*audited](metadata)
	t.Fatal("single query accepted repeated annotations")
}

func TestMetadataAndReadsAreIsolated(t *testing.T) {
	usage := auditUsage()
	record := annotation.NewRecord(usage, readAudit)
	usage.Attributes[0].Name = "changed before preparation"
	metadata := metadataFor(t, record)
	metadata.Usages()[0].Attributes[0].Name = "changed snapshot"
	annotation.Find[audited](metadata).Unwrap().Labels[0] = "changed value"
	annotation.Find[*audited](metadata).Unwrap().Labels[0] = "changed pointer"
	all := annotation.FindAll[audited](metadata)
	all[0].Labels[0] = "changed collection"
	if got := annotation.Find[audited](metadata).Unwrap().Labels; !slices.Equal(got, []string{"orders"}) {
		t.Fatalf("reader shared mutable storage: %v", got)
	}
	attribute := metadata.Usages()[0].Attributes[0]
	if attribute.Name != "enabled" || !attribute.Present || attribute.Origin != annotation.SuppliedOrigin {
		t.Fatalf("metadata mutated: %#v", attribute)
	}
}

func TestConcurrentQueriesOwnTheirValues(t *testing.T) {
	metadata := metadataFor(t, annotation.NewRecord(auditUsage(), readAudit))
	var workers sync.WaitGroup
	for range 8 {
		workers.Go(func() {
			for range 100 {
				value := annotation.Find[*audited](metadata).Unwrap()
				value.Labels[0] = "local"
				if metadata.Usages()[0].Attributes[0].Name != "enabled" {
					t.Error("metadata changed")
				}
			}
		})
	}
	workers.Wait()
}

func TestInvalidRecordsFailBeforePublication(t *testing.T) {
	invalidIdentity := auditUsage()
	invalidIdentity.Definition.Name = ""
	cases := []annotation.Record{
		{},
		annotation.NewRecord(auditUsage(), annotation.ValueFunc[audited](nil)),
		annotation.NewRecord(invalidIdentity, readAudit),
	}
	for _, record := range cases {
		metadata, err := annotation.NewMetadata(record)
		var failure *annotation.Error
		if !errors.As(err, &failure) || failure.Code != annotation.InvalidRecord || len(metadata.Usages()) != 0 {
			t.Fatalf("invalid record published: metadata=%v, error=%v", metadata, err)
		}
	}
}

func TestQueryRejectsNonAnnotationType(t *testing.T) {
	source, err := os.ReadFile("testdata/query/nonannotation.go.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "query_test.go")
	if err := os.WriteFile(file, source, 0o600); err != nil {
		t.Fatal(err)
	}
	command := exec.Command("go", "test", file)
	command.Env = append(os.Environ(), "GOWORK=off")
	output, err := command.CombinedOutput()
	if err == nil || !strings.Contains(string(output), "missing method Identity") {
		t.Fatalf("expected Annotation constraint rejection: %v\n%s", err, output)
	}
}
