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

package webtest_test

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/longxi-go/gosr/pkg/web"
	"github.com/longxi-go/gosr/pkg/web/webtest"
)

func TestMockRequestUsesAnInterfaceAndKeepsRequestHeadersReadOnly(t *testing.T) {
	request, err := webtest.NewRequest(http.MethodPost, "/orders", strings.NewReader("payload"))
	if err != nil {
		t.Fatal(err)
	}
	if err := request.SetHeader("X-Trace-ID", "trace-1"); err != nil {
		t.Fatal(err)
	}
	if err := request.AddHeader("x-trace-id", "trace-2"); err != nil {
		t.Fatal(err)
	}
	if err := request.SetHeader("Accept", "application/json"); err != nil {
		t.Fatal(err)
	}
	names := request.Header().Names()
	if len(names) != 2 || names[0] != "Accept" || names[1] != "X-Trace-Id" {
		t.Fatalf("Header.Names() = %v", names)
	}
	values := request.Header().Values("X-TRACE-ID")
	if len(values) != 2 || values[0] != "trace-1" || values[1] != "trace-2" {
		t.Fatalf("Header.Values() = %v", values)
	}
	values[0] = "changed"
	if got := request.Header().Values("x-trace-id")[0]; got != "trace-1" {
		t.Fatalf("Header.Values() leaked mutable storage: %q", got)
	}
	if err := request.Header().Set("X-Trace-ID", "changed"); !errors.Is(err, web.ErrReadOnlyHeader) {
		t.Fatalf("request Header.Set() error = %v", err)
	}
	if body, err := io.ReadAll(request.Body()); err != nil || string(body) != "payload" {
		t.Fatalf("Body() = %q, %v", body, err)
	}
	if body, err := io.ReadAll(request.Body()); err != nil || len(body) != 0 {
		t.Fatalf("second Body() read = %q, %v", body, err)
	}
}

func TestMockResponseCommitsHeadersAndStatusBeforeWriting(t *testing.T) {
	response := webtest.NewResponse()
	if err := response.Header().Set("Content-Type", "text/plain"); err != nil {
		t.Fatal(err)
	}
	if err := response.SetStatusCode(http.StatusUnauthorized); err != nil {
		t.Fatal(err)
	}
	if response.Committed() {
		t.Fatal("staging status or headers committed the response")
	}
	if response.StatusCode() != http.StatusUnauthorized {
		t.Fatalf("StatusCode() = %d", response.StatusCode())
	}
	if n, err := response.Write([]byte("denied")); err != nil || n != len("denied") {
		t.Fatalf("Write() = %d, %v", n, err)
	}
	if !response.Committed() || response.StatusCode() != http.StatusUnauthorized {
		t.Fatal("Write() did not commit the staged response")
	}
	if string(response.BodyBytes()) != "denied" {
		t.Fatalf("BodyBytes() = %q", response.BodyBytes())
	}
	if err := response.Header().Add("X-Late", "value"); !errors.Is(err, web.ErrResponseCommitted) {
		t.Fatalf("post-commit Header.Add() error = %v", err)
	}
	if err := response.SetStatusCode(http.StatusOK); !errors.Is(err, web.ErrResponseCommitted) {
		t.Fatalf("post-commit SetStatusCode() error = %v", err)
	}
}

func TestMockResponseRejectsNonFinalStatusCodes(t *testing.T) {
	for _, status := range []int{99, 100, 199, 600} {
		response := webtest.NewResponse()
		if err := response.SetStatusCode(status); !errors.Is(err, web.ErrInvalidStatusCode) {
			t.Fatalf("SetStatusCode(%d) error = %v", status, err)
		}
	}
}

func TestMockResponseAcceptsFinalStatusCodeBounds(t *testing.T) {
	for _, status := range []int{http.StatusOK, 599} {
		response := webtest.NewResponse()
		if err := response.SetStatusCode(status); err != nil {
			t.Fatalf("SetStatusCode(%d) = %v", status, err)
		}
		if response.StatusCode() != status {
			t.Fatalf("StatusCode() = %d, want %d", response.StatusCode(), status)
		}
	}
}

func TestMockHeaderRejectsInvalidNamesAndLineBreaks(t *testing.T) {
	response := webtest.NewResponse()
	if err := response.Header().Set("Bad Header", "value"); !errors.Is(err, web.ErrInvalidHeaderName) {
		t.Fatalf("invalid name error = %v", err)
	}
	if err := response.Header().Set("X-Value", "first\r\nsecond"); !errors.Is(err, web.ErrInvalidHeaderValue) {
		t.Fatalf("invalid value error = %v", err)
	}
}

func TestMockResponseCommitWithoutBodyAndFlush(t *testing.T) {
	response := webtest.NewResponse()
	if response.StatusCode() != http.StatusOK || response.Committed() {
		t.Fatalf("initial response state = status %d, committed %t", response.StatusCode(), response.Committed())
	}
	if err := response.Commit(); err != nil {
		t.Fatal(err)
	}
	if !response.Committed() {
		t.Fatal("Commit() did not commit the response")
	}
	if err := response.Flush(); err != nil {
		t.Fatalf("Flush() after commit = %v", err)
	}
	if response.FlushCount() != 1 {
		t.Fatalf("FlushCount() = %d", response.FlushCount())
	}
}

func TestMockResponseFlushCommitsAndTracksFlushes(t *testing.T) {
	response := webtest.NewResponse()
	if err := response.Flush(); err != nil {
		t.Fatal(err)
	}
	if !response.Committed() || response.FlushCount() != 1 {
		t.Fatalf("Flush() state = committed %t, flushes %d", response.Committed(), response.FlushCount())
	}
}
