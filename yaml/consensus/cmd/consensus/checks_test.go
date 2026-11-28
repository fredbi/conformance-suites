// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package main

import "testing"

func TestOutdentedBlockScalar(t *testing.T) {
	// Each true case is accepted by perlref and rejected by libfyaml; each false one is answered alike by both.
	for _, tc := range []struct {
		src  string
		want bool
	}{
		{"- - >-\nx\n", true},
		{"? - >-\nx\n", true},
		{"- a: >-\nx\n", true},
		{"a:\n  - >-\nx\n", true},
		{"a:\n  - - >-\n  x\n", true},
		{"a:\n     ? - >-\n    x\n", true},
		{"- - |\n\n\nx\n", true},
		{"- - &a !t >- # c\nx\n", true},
		{"     ?\n          - >-\n    2iY7h#\n", true},
		{"- >-\nx\n", false},        // n = 0: m = 0, rejected by both
		{"- - >-\n x\n", false},     // m = -1, rejected by both
		{"- - >-\n   x\n", false},   // m = 1, valid
		{"- - >2\nx\n", false},      // an indentation indicator
		{">-\nx\n", false},          // the root's n = -1
		{"a:\n  >-\nx\n", false},    // n not on the header line
		{"- - >-\n\n", false},       // no content line
		{"- \"a |\" b\nx\n", false}, // no header
		{"- - x >-\ny\n", false},    // ">-" inside a plain scalar
	} {
		if got := outdentedBlockScalar([]byte(tc.src)); got != tc.want {
			t.Errorf("outdentedBlockScalar(%q) = %v, want %v", tc.src, got, tc.want)
		}
	}
}
