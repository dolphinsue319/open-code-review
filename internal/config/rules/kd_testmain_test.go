// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package rules

import "os"

// Upstream tests in this package assume the repository rule.json is always
// loaded. Keep that assumption for them; the kd tests override it per test.
// init rather than TestMain: upstream has its own TestMain in this package.
func init() {
	_ = os.Setenv(TrustRepoRulesEnv, "1")
}
