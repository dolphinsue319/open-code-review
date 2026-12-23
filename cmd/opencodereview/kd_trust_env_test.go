// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package main

import (
	"os"

	"github.com/alibaba/open-code-review/internal/config/rules"
)

// Upstream tests in this package expect the repository rule.json to load.
func init() {
	_ = os.Setenv(rules.TrustRepoRulesEnv, "1")
}
