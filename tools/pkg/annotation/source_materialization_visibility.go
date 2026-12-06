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
	"go/types"
)

// literalType preserves accessible aliases, including aliases that deliberately
// hide private representations. Private aliases are expanded without changing
// Go type identity. Named slice elements need not be spelled in a literal.
func literalType(typ types.Type, local string) (types.Type, error) {
	switch value := typ.(type) {
	case *types.Alias:
		if !visibleObject(value.Obj(), local) {
			return literalType(value.Rhs(), local)
		}
		return visibleInstantiation(value, value.Origin(), value.TypeArgs(), local)
	case *types.Named:
		if visibleObject(value.Obj(), local) {
			return visibleInstantiation(value, value.Origin(), value.TypeArgs(), local)
		}
	case *types.Basic:
		return typ, nil
	case *types.Slice:
		element, err := literalType(value.Elem(), local)
		if err != nil {
			return nil, err
		}
		return types.NewSlice(element), nil
	case *types.Pointer:
		element, err := literalType(value.Elem(), local)
		if err != nil {
			return nil, err
		}
		return types.NewPointer(element), nil
	case *types.Array:
		element, err := literalType(value.Elem(), local)
		if err != nil {
			return nil, err
		}
		return types.NewArray(element, value.Len()), nil
	case *types.Map:
		key, err := literalType(value.Key(), local)
		if err != nil {
			return nil, err
		}
		element, err := literalType(value.Elem(), local)
		if err != nil {
			return nil, err
		}
		return types.NewMap(key, element), nil
	case *types.Chan:
		element, err := literalType(value.Elem(), local)
		if err != nil {
			return nil, err
		}
		return types.NewChan(value.Dir(), element), nil
	}
	return nil, fmt.Errorf(inaccessibleMaterializedTypeFormat, typ)
}

func visibleObject(object *types.TypeName, local string) bool {
	return object.Pkg() == nil || object.Pkg().Path() == local || object.Exported()
}

func visibleInstantiation(typ, origin types.Type, arguments *types.TypeList, local string) (types.Type, error) {
	if arguments.Len() == 0 {
		return typ, nil
	}
	values := make([]types.Type, arguments.Len())
	for index := range values {
		value, err := literalType(arguments.At(index), local)
		if err != nil {
			return nil, err
		}
		values[index] = value
	}
	return types.Instantiate(nil, origin, values, false)
}
