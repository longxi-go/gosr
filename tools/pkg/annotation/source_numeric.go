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
	"go/constant"
	"go/token"
	"go/types"
	"math"
	"runtime"
	"strings"

	core "github.com/longxi-go/gosr/pkg/annotation"
)

const (
	defaultCompiler                     = "gc"
	bitsPerByte                         = 8
	maximumIntegerBits                  = 64
	positiveSign                        = '+'
	negativeSign                        = '-'
	invalidNumericFieldTypeMessage      = "numeric attribute requires a basic Go type"
	floatingPointLiteralOverflowsFormat = "floating-point literal overflows %s"
	integerLiteralOverflowsFormat       = "integer literal overflows %s"
)

func checkNumeric(text string, typ types.Type, kind core.ValueKind, sizes types.Sizes) error {
	if typ == nil {
		return nil
	}
	basic, ok := typ.Underlying().(*types.Basic)
	if !ok {
		return errors.New(invalidNumericFieldTypeMessage)
	}
	syntax := token.INT
	if kind == core.FloatKind {
		syntax = token.FLOAT
	}
	sign := token.ADD
	if strings.HasPrefix(text, string(negativeSign)) {
		sign = token.SUB
	}
	unsigned := strings.TrimPrefix(text, string(positiveSign))
	unsigned = strings.TrimPrefix(unsigned, string(negativeSign))
	value := constant.MakeFromLiteral(unsigned, syntax, 0)
	if sign == token.SUB {
		value = constant.UnaryOp(token.SUB, value, 0)
	}
	if kind == core.FloatKind {
		return checkFloatBounds(value, basic, typ)
	}
	return checkIntegerBounds(value, basic, typ, sizes)
}

func checkFloatBounds(value constant.Value, basic *types.Basic, typ types.Type) error {
	if basic.Kind() == types.Float32 {
		number, _ := constant.Float32Val(value)
		if math.IsInf(float64(number), 0) {
			return fmt.Errorf(floatingPointLiteralOverflowsFormat, typ)
		}
	} else {
		number, _ := constant.Float64Val(value)
		if math.IsInf(number, 0) {
			return fmt.Errorf(floatingPointLiteralOverflowsFormat, typ)
		}
	}
	return nil
}

func checkIntegerBounds(value constant.Value, basic *types.Basic, typ types.Type, sizes types.Sizes) error {
	if sizes == nil {
		sizes = types.SizesFor(defaultCompiler, runtime.GOARCH)
	}
	bits := sizes.Sizeof(basic) * bitsPerByte
	if basic.Info()&types.IsUnsigned != 0 {
		number, ok := constant.Uint64Val(value)
		if !ok || (bits < maximumIntegerBits && number >= uint64(1)<<bits) {
			return fmt.Errorf(integerLiteralOverflowsFormat, typ)
		}
		return nil
	}
	number, ok := constant.Int64Val(value)
	if !ok {
		return fmt.Errorf(integerLiteralOverflowsFormat, typ)
	}
	if bits < maximumIntegerBits {
		magnitude := int64(1) << (bits - 1)
		if number < -magnitude || number > magnitude-1 {
			return fmt.Errorf(integerLiteralOverflowsFormat, typ)
		}
	}
	return nil
}
