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

package atcommand

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/longxi-go/gosr/tools/pkg/annotation/generate"
)

const (
	generateCommand            = "generate"
	checkCommand               = "check"
	helpCommand                = "help"
	helpFlag                   = "--help"
	shortHelpFlag              = "-h"
	usage                      = "atctl generate|check --roots <patterns> [--dir <directory>] [--tags <tags>]\n"
	missingCommandMessage      = "atctl requires generate or check"
	unknownCommandFormat       = "unknown atctl command %q"
	unexpectedArgumentsMessage = "atctl accepts roots through --roots, not positional arguments"
	rootsFlag                  = "roots"
	dirFlag                    = "dir"
	tagsFlag                   = "tags"
	rootsDefault               = "."
	rootsSeparator             = ","
	tagsBuildFlag              = "-tags="
	outputLineFormat           = "%s\n"
)

// Run validates arguments before invoking the fixed generation pipeline.
// args excludes the executable name. out receives help, flag diagnostics and
// generated paths; the caller retains ownership of the writer.
func Run(ctx context.Context, args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(missingCommandMessage)
	}
	// 1. Handle help and reject unsupported commands before loading source.
	command := args[0]
	if command == helpCommand || command == helpFlag || command == shortHelpFlag {
		_, err := io.WriteString(out, usage)
		return err
	}
	if command != generateCommand && command != checkCommand {
		return fmt.Errorf(unknownCommandFormat, command)
	}
	// 2. Translate command flags into the shared pipeline options.
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(out)
	roots := flags.String(rootsFlag, rootsDefault, "comma-separated Go package patterns")
	dir := flags.String(dirFlag, "", "target module or workspace directory")
	tags := flags.String(tagsFlag, "", "Go build tags")
	if err := flags.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return errors.New(unexpectedArgumentsMessage)
	}
	options := generate.Options{
		Dir:   *dir,
		Roots: strings.Split(*roots, rootsSeparator),
		Check: command == checkCommand,
	}
	if *tags != "" {
		options.BuildFlags = []string{tagsBuildFlag + *tags}
	}
	// 3. Publish paths only after the pipeline completes successfully.
	report, err := generate.Run(ctx, options)
	if err != nil {
		return err
	}
	for _, path := range report.Files {
		if _, err := fmt.Fprintf(out, outputLineFormat, path); err != nil {
			return err
		}
	}
	return nil
}
