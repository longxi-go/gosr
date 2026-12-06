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

package atcommand_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/longxi-go/gosr/tools/internal/atcommand"
)

func TestUsageAndInvalidArguments(t *testing.T) {
	var output bytes.Buffer
	if err := atcommand.Run(context.Background(), []string{"help"}, &output); err != nil || !strings.Contains(output.String(), "atctl generate") {
		t.Fatalf("help: %v: %s", err, output.String())
	}
	for _, args := range [][]string{
		{},
		{
			"unknown",
		},
		{
			"generate",
			"--unknown",
		},
		{
			"check",
			"unexpected",
		},
	} {
		if err := atcommand.Run(context.Background(), args, &output); err == nil {
			t.Fatalf("invalid arguments accepted: %v", args)
		}
	}
}

func TestSubcommandHelpDoesNotRunGeneration(t *testing.T) {
	for _, command := range []string{"generate", "check"} {
		for _, flag := range []string{"--help", "-h"} {
			var output bytes.Buffer
			if err := atcommand.Run(context.Background(), []string{command, flag}, &output); err != nil || !strings.Contains(output.String(), "roots") {
				t.Fatalf("%s %s: %v: %s", command, flag, err, output.String())
			}
		}
	}
}
