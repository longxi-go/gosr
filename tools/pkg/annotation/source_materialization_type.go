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
	"fmt"
	"go/types"
	"strconv"
	"strings"

	core "github.com/longxi-go/gosr/pkg/annotation"
)

const (
	inaccessibleMaterializedTypeFormat  = "runtime annotation cannot name inaccessible type %s"
	unsupportedMaterializedValueMessage = "runtime annotation contains an unsupported value"
	listLiteralFormat                   = "%s{%s}"
	literalSeparator                    = ", "
)

func annotationIdentityType(schema *sourceSchema) (types.Type, error) {
	method := types.NewMethodSet(schema.typeName).Lookup(nil, identityMethodName)
	if method == nil {
		return nil, errors.New(missingAnnotationMethodMessage)
	}
	signature, ok := method.Obj().Type().(*types.Signature)
	if !ok || signature.Params().Len() != 0 || signature.Results().Len() != 1 || signature.TypeParams().Len() != 0 {
		return nil, errors.New(missingAnnotationMethodMessage)
	}
	result := types.Unalias(signature.Results().At(0).Type())
	named, ok := result.(*types.Named)
	if !ok || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != corePackage || named.Obj().Name() != identityTypeName {
		return nil, errors.New(missingAnnotationMethodMessage)
	}
	return result, nil
}

func materializedLiteral(options MaterializeOptions, typ types.Type, value core.Value) (string, error) {
	switch value.Kind() {
	case core.StringKind:
		text, _ := value.Scalar()
		return strconv.Quote(text), nil
	case core.BoolKind, core.IntegerKind, core.FloatKind:
		text, _ := value.Scalar()
		return text, nil
	case core.TypeRefKind:
		reference, _ := value.Reference()
		visible, err := literalType(typ, options.PackagePath)
		if err != nil {
			return "", err
		}
		return referenceExpression(options.Imports.Type(visible), reference), nil
	case core.ListKind:
		visible, err := literalType(typ, options.PackagePath)
		if err != nil {
			return "", err
		}
		slice, ok := typ.Underlying().(*types.Slice)
		if !ok {
			return "", errors.New(unsupportedMaterializedValueMessage)
		}
		var elements []string
		for _, item := range value.Items() {
			literal, err := materializedLiteral(options, slice.Elem(), item)
			if err != nil {
				return "", err
			}
			elements = append(elements, literal)
		}
		return fmt.Sprintf(listLiteralFormat, options.Imports.Type(visible), strings.Join(elements, literalSeparator)), nil
	default:
		return "", errors.New(unsupportedMaterializedValueMessage)
	}
}
