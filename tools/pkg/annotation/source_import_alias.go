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
	"errors"
	"go/token"
)

func (f *SourceFile) importAlias(arguments map[string]string, path string) (string, error) {
	for name := range arguments {
		if name != importAliasAttribute && name != importPathAttribute {
			return "", errors.New(missingImportAttributesMessage)
		}
	}
	text, supplied := arguments[importAliasAttribute]
	if !supplied {
		return f.compiler.packageName(path)
	}
	alias, err := stringLiteral(text, false)
	if err != nil || !token.IsIdentifier(alias) || alias == blankIdentifier {
		return "", errors.New(invalidAnnotationImportAliasMessage)
	}
	return alias, nil
}
