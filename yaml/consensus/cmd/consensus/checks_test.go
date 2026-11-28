// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"strings"
	"testing"
)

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

func TestLongImplicitKey(t *testing.T) {
	k1024, k1025 := strings.Repeat("k", 1024), strings.Repeat("k", 1025)

	for _, tc := range []struct {
		name, src string
		want      bool
	}{
		{"1025 characters", k1025 + ": v\n", true},
		{"1025 characters, then the end of the line", k1025 + ":\n  v\n", true},
		{"1025 characters in a block sequence", "- " + k1025 + ": v\n", true},
		{"1025 characters, indented", "a:\n  " + k1025 + ": v\n", true},
		{"1024 characters", k1024 + ": v\n", false},
		{"1024 runes of two bytes each", strings.Repeat("é", 1024) + ": v\n", false},
		{"an explicit key", "? " + k1025 + "\n: v\n", false},
		{"a long value", "a: " + k1025 + "\n", false},
		{"a long plain scalar with no colon", k1025 + "\n", false},
		{"a colon inside the key", k1024 + ":x" + ": v\n", true},
		{"a quoted key", "\"" + k1025 + "\": v\n", false},
		{"a flow mapping", "{" + k1025 + ": v}\n", false},
	} {
		if got := longImplicitKey([]byte(tc.src)); got != tc.want {
			t.Errorf("%s: longImplicitKey = %v, want %v", tc.name, got, tc.want)
		}
	}
}
