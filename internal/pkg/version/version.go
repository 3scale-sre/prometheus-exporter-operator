/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package version

import "fmt"

// version is written by the release tooling; keep the quoted form stable.
var (
	version string = "v0.10.1-alpha.1"
	commit  string = "unknown"
	date    string = "unknown"
)

// Current returns the operator version.
func Current() string {
	return version
}

// String returns version, commit and build date.
func String() string {
	return fmt.Sprintf("%s (commit: %s, built: %s)", version, commit, date)
}
