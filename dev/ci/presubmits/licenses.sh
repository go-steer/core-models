#!/usr/bin/env bash
# Copyright 2026 Google LLC
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# licenses.sh — presubmit: enforce permissive-only dependency licenses
# over every Go module using go-licenses.
#
# These scripts are exactly what CI runs (.github/workflows/ci.yml); run
# dev/ci/presubmits/all.sh locally before pushing.

set -euo pipefail
. "$(dirname "$0")/../../tools/common.sh"

ALLOWED_LICENSES="Apache-2.0,MIT,BSD-2-Clause,BSD-3-Clause,ISC"

each_module go run github.com/google/go-licenses/v2@v2.0.1 check ./... \
  --allowed_licenses="${ALLOWED_LICENSES}"
