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

// CleanupFunc explicitly declares framework-owned resource release; arbitrary user
// defers do not become cleanup callbacks by name or signature.
type CleanupFunc = func() error

// Phase identifies the framework callback that produced an additional failure.
type Phase string

const (
	ObservationExit Phase = "observation_exit"
	Cleanup         Phase = "cleanup"
)

// Diagnostic reports failures that must not replace an existing business panic.
// The report path does not reenter business Advice or event publication.
type Diagnostic struct {
	Phase   Phase
	Failure any
}

// ReportFunc must not terminate its goroutine or process. Implementations isolate
// its error/panic behavior from the business result.
type ReportFunc = func(Diagnostic)
