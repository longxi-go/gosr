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
	"go/token"
	"go/types"
	"strconv"
	"strings"

	core "github.com/longxi-go/gosr/pkg/annotation"
	"github.com/longxi-go/gosr/pkg/codegen/imports"
)

const (
	identityExpressionFormat  = "%sIdentity{PackagePath: %s, Name: %s}"
	referenceExpressionFormat = "%s{Expression: %s, PackagePath: %s, Name: %s}"
	positionExpressionFormat  = "%s{Filename: %s, Offset: %d, Line: %d, Column: %d}"
	valueConstructorFormat    = "%s%s(%s)"
	numericValueNameFormat    = "attributeValue%d"
	tokenPackagePath          = "go/token"
	tokenPackageName          = "token"
	positionTypeName          = "Position"
	stringValueConstructor    = "String"
	boolValueConstructor      = "Bool"
	integerValueConstructor   = "Integer"
	floatValueConstructor     = "Float"
	referenceValueConstructor = "Reference"
	listValueConstructor      = "List"
	typeRefTypeName           = "TypeRef"
	invalidValueLiteral       = "Value{}"
	structTargetSymbol        = "StructTarget"
	interfaceTargetSymbol     = "InterfaceTarget"
	functionTargetSymbol      = "FunctionTarget"
	methodTargetSymbol        = "MethodTarget"
	fieldTargetSymbol         = "FieldTarget"
	targetConversionFormat    = "%sTarget(%s)"
	suppliedOriginSymbol      = "SuppliedOrigin"
	defaultOriginSymbol       = "DefaultOrigin"
	absentOriginSymbol        = "AbsentOrigin"
)

func identityExpression(prefix string, identity core.Identity) string {
	return fmt.Sprintf(identityExpressionFormat, prefix, strconv.Quote(identity.PackagePath), strconv.Quote(identity.Name))
}

func referenceExpression(typeName string, reference core.TypeRef) string {
	return fmt.Sprintf(referenceExpressionFormat, typeName,
		strconv.Quote(reference.Expression), strconv.Quote(reference.PackagePath), strconv.Quote(reference.Name))
}

func positionExpression(set *imports.Set, position token.Position) string {
	return fmt.Sprintf(positionExpressionFormat, positionType(set), strconv.Quote(position.Filename),
		position.Offset, position.Line, position.Column)
}

func positionType(set *imports.Set) string {
	pkg := types.NewPackage(tokenPackagePath, tokenPackageName)
	object := types.NewTypeName(token.NoPos, pkg, positionTypeName, nil)
	return set.Type(types.NewNamed(object, types.NewStruct(nil, nil), nil))
}

func targetExpression(prefix string, target core.Target) string {
	switch target {
	case core.StructTarget:
		return prefix + structTargetSymbol
	case core.InterfaceTarget:
		return prefix + interfaceTargetSymbol
	case core.FunctionTarget:
		return prefix + functionTargetSymbol
	case core.MethodTarget:
		return prefix + methodTargetSymbol
	case core.FieldTarget:
		return prefix + fieldTargetSymbol
	default:
		return fmt.Sprintf(targetConversionFormat, prefix, strconv.Quote(string(target)))
	}
}

func originExpression(prefix string, origin core.Origin) string {
	switch origin {
	case core.SuppliedOrigin:
		return prefix + suppliedOriginSymbol
	case core.DefaultOrigin:
		return prefix + defaultOriginSymbol
	default:
		return prefix + absentOriginSymbol
	}
}

func (v *materializedView) metadataValue(value core.Value) string {
	text, _ := value.Scalar()
	constructor := ""
	switch value.Kind() {
	case core.StringKind:
		return fmt.Sprintf(valueConstructorFormat, v.Core, stringValueConstructor, strconv.Quote(text))
	case core.BoolKind:
		return fmt.Sprintf(valueConstructorFormat, v.Core, boolValueConstructor, text)
	case core.IntegerKind, core.FloatKind:
		constructor = integerValueConstructor
		if value.Kind() == core.FloatKind {
			constructor = floatValueConstructor
		}
		name := fmt.Sprintf(numericValueNameFormat, len(v.Numbers))
		v.Numbers = append(v.Numbers, numericInitializer{
			Name:        name,
			Constructor: v.Core + constructor,
			Literal:     strconv.Quote(text),
		})
		return name
	case core.TypeRefKind:
		reference, _ := value.Reference()
		literal := referenceExpression(v.Core+typeRefTypeName, reference)
		return fmt.Sprintf(valueConstructorFormat, v.Core, referenceValueConstructor, literal)
	case core.ListKind:
		var items []string
		for _, item := range value.Items() {
			items = append(items, v.metadataValue(item))
		}
		return fmt.Sprintf(valueConstructorFormat, v.Core, listValueConstructor, strings.Join(items, literalSeparator))
	default:
		return v.Core + invalidValueLiteral
	}
}
