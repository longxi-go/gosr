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

package aop

import "strings"

// Code classifies framework failures independently of business errors. Its
// string form uses the stable "aop:" prefix for diagnostics and log searches.
type Code string

const (
	codePrefix      = "aop:"
	nilErrorText    = "<nil>"
	errorSeparator  = ": "
	methodSeparator = "."
	methodLabel     = "method="
	bindingLabel    = "binding="
)

const (
	InvalidSignature  Code = codePrefix + "invalid_signature"
	ProtocolMisuse    Code = codePrefix + "protocol_misuse"
	AdmissionRejected Code = codePrefix + "admission_rejected"
	CleanupFailed     Code = codePrefix + "cleanup_failed"
	InvalidValue      Code = codePrefix + "invalid_value"
	InvalidArgument   Code = codePrefix + "invalid_argument"
	InvalidResult     Code = codePrefix + "invalid_result"
	AssemblyFailed    Code = codePrefix + "assembly_failed"
)

// Error preserves typed classification and operational causes independently.
type Error struct {
	Code    Code
	Cause   error
	Method  MethodIdentity
	Binding string
	Message string
}

func (e *Error) Error() string {
	if e == nil {
		return nilErrorText
	}
	parts := []string{string(e.Code)}
	if e.Method.BeanID != "" || e.Method.Name != "" {
		parts = append(parts, methodLabel+e.Method.BeanID+methodSeparator+e.Method.Name)
	}
	if e.Binding != "" {
		parts = append(parts, bindingLabel+e.Binding)
	}
	if e.Message != "" {
		parts = append(parts, e.Message)
	}
	if e.Cause != nil {
		parts = append(parts, e.Cause.Error())
	}
	return strings.Join(parts, errorSeparator)
}

// Unwrap preserves the operational cause, including for a nil receiver.
func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// Is matches a nonempty framework category independently of diagnostic context.
// Causes remain discoverable through Unwrap.
func (e *Error) Is(target error) bool {
	other, ok := target.(*Error)
	return ok && e != nil && other != nil && e.Code != "" && e.Code == other.Code
}
