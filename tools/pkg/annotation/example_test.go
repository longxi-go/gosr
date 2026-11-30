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
	"context"
	"fmt"
	"go/parser"
	"go/token"
	"path/filepath"
	"runtime"

	core "github.com/longxi-go/gosr/pkg/annotation"
	"github.com/longxi-go/gosr/tools/pkg/annotation"
)

func ExampleSourceCompiler() {
	compiler, err := annotation.NewSourceCompiler(context.Background(), annotation.SourceOptions{
		Dir: exampleSourceModule(),
	})
	if err != nil {
		panic(err)
	}
	fs := token.NewFileSet()
	syntax, err := parser.ParseFile(fs, "configuration.go", `package application
// +at:props:ConfigurationProperties:prefix=""
type Configuration struct{}`, parser.ParseComments)
	if err != nil {
		panic(err)
	}
	scope := compiler.Scope()
	file, err := scope.File(fs, syntax)
	if err != nil {
		panic(err)
	}
	usages, err := file.Parse(syntax.Comments[0], core.StructTarget)
	if err != nil {
		panic(err)
	}
	prefix := usages[0].Attributes[0]
	scalar, _ := prefix.Value.Scalar()
	fmt.Println(usages[0].Definition.Name, prefix.Present, scalar == "")
	// Output: ConfigurationProperties true true
}

// The executable repository example explicitly selects the module containing
// these schemas. A generator supplies the application's selected module instead.
func exampleSourceModule() string {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		panic("cannot locate source schema example")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(filename), "../../.."))
}
