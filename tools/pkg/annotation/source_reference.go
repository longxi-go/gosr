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

package annotation

import (
	"fmt"
	"go/ast"
	"go/token"
	"strconv"
	"strings"

	core "github.com/longxi-go/gosr/pkg/annotation"
)

const (
	importAliasAttribute       = "alias"
	importPathAttribute        = "path"
	maximumImportAttributes    = 2
	identityValidationTypeName = "Schema"
	cgoImportPath              = "C"
)

const (
	malformedAnnotationImportMessage    = "malformed annotation import"
	missingImportAttributesMessage      = "annotation import requires path and accepts an optional alias"
	invalidAnnotationImportAliasMessage = "invalid annotation import alias"
	unquotedImportPathMessage           = "annotation import path must be quoted"
	duplicateImportAliasPrefix          = "duplicate annotation import alias "
	conflictingImportAliasPrefix        = "annotation import alias conflicts with Go import "
	unknownAnnotationNamespaceFormat    = "unknown annotation namespace %s"
	unresolvedAnnotationAliasFormat     = "unresolved annotation alias %s"
	requiredNamespaceFormat             = "annotation namespace is required in %q"
	annotationFormat                    = "%s: annotation: %s"
)

// SourceFile keeps aliases local to one AST file. Consumers choose semantic
// targets explicitly, including interface methods and ordinary receiver methods.
type SourceFile struct {
	compiler   *SourceCompiler
	fset       *token.FileSet
	ast        *ast.File
	aliases    map[string]string
	goAliases  map[string]string
	dotImports []string
}

func (c *SourceCompiler) sourceFile(fs *token.FileSet, file *ast.File) (*SourceFile, error) {
	result := &SourceFile{
		compiler:  c,
		fset:      fs,
		ast:       file,
		aliases:   make(map[string]string),
		goAliases: make(map[string]string),
	}
	// 1. Collect Go import names for type references and detect alias conflicts.
	// A Go import alone does not register an annotation shorthand.
	for _, spec := range file.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return nil, err
		}
		if path == cgoImportPath {
			continue
		}
		name := ""
		if spec.Name == nil {
			name, err = c.packageName(path)
			if err != nil {
				return nil, result.problem(spec.Pos(), err.Error())
			}
		}
		if spec.Name != nil {
			name = spec.Name.Name
		}
		if name == dotImportName {
			result.dotImports = append(result.dotImports, path)
		}
		if name != blankIdentifier && name != dotImportName {
			result.goAliases[name] = path
		}
	}
	// 2. Read all explicit annotation imports before any declaration is parsed;
	// their scope is this file regardless of comment order.
	for _, group := range file.Comments {
		for _, comment := range group.List {
			raw := commentLine(comment)
			if !strings.HasPrefix(raw, core.ImportPrefix) {
				continue
			}
			rest, ok := strings.CutPrefix(raw, core.ImportPrefix+string(namespaceSeparator))
			if !ok {
				return nil, result.problem(comment.Pos(), malformedAnnotationImportMessage)
			}
			arguments, err := parseArguments(rest, false)
			if err != nil {
				return nil, result.problem(comment.Pos(), err.Error())
			}
			if len(arguments) == 0 || len(arguments) > maximumImportAttributes {
				return nil, result.problem(comment.Pos(), missingImportAttributesMessage)
			}
			path, err := stringLiteral(arguments[importPathAttribute], true)
			if err != nil {
				return nil, result.problem(comment.Pos(), unquotedImportPathMessage)
			}
			if err := (core.Identity{
				PackagePath: path,
				Name:        identityValidationTypeName,
			}).Validate(); err != nil {
				return nil, result.problem(comment.Pos(), err.Error())
			}
			alias, err := result.importAlias(arguments, path)
			if err != nil {
				return nil, result.problem(comment.Pos(), err.Error())
			}
			if _, exists := result.aliases[alias]; exists {
				return nil, result.problem(comment.Pos(), duplicateImportAliasPrefix+alias)
			}
			if existing := result.goAliases[alias]; existing != "" && existing != path {
				return nil, result.problem(comment.Pos(), conflictingImportAliasPrefix+alias)
			}
			result.aliases[alias] = path
		}
	}
	return result, nil
}

func (f *SourceFile) identity(reference string) (core.Identity, error) {
	namespace, qualified, hasNamespace := strings.Cut(reference, string(namespaceSeparator))
	if !hasNamespace || strings.ContainsAny(namespace, string(qualifierSeparator)+string(packageSeparator)) {
		return core.Identity{}, fmt.Errorf(requiredNamespaceFormat, reference)
	}
	if !token.IsIdentifier(namespace) || namespace == blankIdentifier {
		return core.Identity{}, fmt.Errorf(invalidNamespaceFormat, namespace)
	}
	if namespace != core.CustomNamespace && f.compiler.builtins[namespace] == nil {
		return core.Identity{}, fmt.Errorf(unknownAnnotationNamespaceFormat, namespace)
	}
	// Framework short names resolve through catalogs; a custom short name
	// resolves only in the declaring file's Go package, without import fallback.
	prefix, name, qualifiedReference := strings.CutLast(qualified, string(qualifierSeparator))
	if !qualifiedReference {
		name = qualified
		if namespace == core.CustomNamespace {
			return f.localAnnotationIdentity(name)
		}
		identity, ok := f.compiler.builtins[namespace][name]
		if !ok {
			return core.Identity{}, fmt.Errorf(unknownBuiltinAnnotationFormat, namespace, name)
		}
		return identity, nil
	}
	path := prefix
	if !strings.ContainsRune(prefix, packageSeparator) {
		path = f.aliases[prefix]
		if path == "" {
			return core.Identity{}, fmt.Errorf(unresolvedAnnotationAliasFormat, prefix)
		}
	}
	identity := core.Identity{
		PackagePath: path,
		Name:        name,
	}
	if err := identity.Validate(); err != nil {
		return core.Identity{}, err
	}
	if err := f.compiler.builtins.validateReference(namespace, identity); err != nil {
		return core.Identity{}, err
	}
	return identity, nil
}

func (f *SourceFile) position(pos token.Pos) token.Position {
	if f.fset == nil {
		return token.Position{}
	}
	return f.fset.Position(pos)
}

func (f *SourceFile) problem(pos token.Pos, message string) error {
	position := f.position(pos)
	return fmt.Errorf(annotationFormat, position, message)
}

func commentLine(comment *ast.Comment) string {
	line, ok := strings.CutPrefix(comment.Text, lineCommentPrefix)
	if !ok {
		return ""
	}
	return strings.TrimSpace(line)
}

func splitApplication(raw string) (string, string, error) {
	raw = strings.TrimPrefix(raw, core.UsagePrefix)
	// A namespace colon precedes its type; the next colon begins attributes.
	first := strings.IndexAny(raw, applicationSeparators)
	if first < 0 {
		return raw, "", nil
	}
	if raw[first] == attributeAssignment {
		return raw[:first], raw[first:], nil
	}
	prefix := raw[:first]
	if strings.ContainsRune(prefix, qualifierSeparator) || strings.ContainsRune(prefix, packageSeparator) {
		return prefix, raw[first+1:], nil
	}
	second := strings.IndexAny(raw[first+1:], applicationSeparators)
	if second < 0 {
		return raw, "", nil
	}
	second += first + 1
	if raw[second] == attributeAssignment {
		return raw[:second], raw[second:], nil
	}
	return raw[:second], raw[second+1:], nil
}
