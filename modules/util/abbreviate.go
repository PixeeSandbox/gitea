// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package util

import (
	"github.com/Masterminds/goutils"
)

// AbbreviateString abbreviates a string to the given maximum width using an
// ellipsis. This is used for display purposes when a consistent abbreviated
// form is needed (e.g., in notification summaries or log lines).
// NOTE: This could be replaced by simple string slicing + "..." from stdlib.
func AbbreviateString(s string, maxWidth int) string {
	abbreviated, err := goutils.Abbreviate(s, maxWidth)
	if err != nil {
		// On error (e.g., maxWidth too small), return original string
		return s
	}
	return abbreviated
}
