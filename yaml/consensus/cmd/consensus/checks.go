// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"strings"
	"unicode/utf8"
)

// checks are the source checks a departure names with match.check, for a shape a pattern cannot test.
var checks = map[string]func(src []byte) bool{
	"outdented-block-scalar": outdentedBlockScalar,
	"long-implicit-key":      longImplicitKey,
}

// maxImplicitKey is the bound 7.4.2 puts on an implicit key: the ":" stands at most 1024 characters past its start.
const maxImplicitKey = 1024

// longImplicitKey reports whether a line of src holds a block mapping entry whose implicit key runs more than
// maxImplicitKey characters before its ":": "k" written 1025 times, then ": v".
//
// The key starts after the indentation and any "-" indicators. The ":" is the first one followed by a space, a tab
// or the end of the line. A line opening with "?", "#", a quote or a flow indicator is skipped.
func longImplicitKey(src []byte) bool {
	for line := range bytes.SplitSeq(src, []byte("\n")) {
		key := bytes.TrimLeft(line, " ")
		for len(key) > 1 && key[0] == '-' && (key[1] == ' ' || key[1] == '\t') {
			key = bytes.TrimLeft(key[1:], " \t")
		}
		if len(key) == 0 || strings.IndexByte("?#'\"[{", key[0]) >= 0 {
			continue
		}
		for i, b := range key {
			if b == ':' && (i+1 == len(key) || key[i+1] == ' ' || key[i+1] == '\t' || key[i+1] == '\r') {
				if utf8.RuneCount(key[:i]) > maxImplicitKey {
					return true
				}

				break
			}
		}
	}

	return false
}

// outdentedBlockScalar reports whether src holds a block scalar header with no indentation indicator, at a node
// indented n, whose first content line is indented n-2 or less: "- - >-\nx\n", where n is 2 and the line has no
// space.
//
// n is read off the header line alone: the column of the last "-", "?" or ":" indicator, or of the implicit key
// when the header is a mapping value. A header with neither, such as ">-" on a line of its own, is skipped, since
// its n depends on the lines above.
func outdentedBlockScalar(src []byte) bool {
	lines := bytes.Split(src, []byte("\n"))
	for i, line := range lines {
		n, ok := headerIndent(line)
		if !ok {
			continue
		}
		for _, next := range lines[i+1:] {
			if len(bytes.TrimLeft(next, " ")) == 0 {
				continue
			}
			if spaces := len(next) - len(bytes.TrimLeft(next, " ")); spaces <= n-2 {
				return true
			}

			break
		}
	}

	return false
}

// headerIndent returns the indentation n of the node a block scalar header on line belongs to, when line ends in
// a header with no indentation indicator and n can be read off the line.
func headerIndent(line []byte) (int, bool) {
	at := headerAt(line)
	if at < 0 {
		return 0, false
	}

	n, pos := -1, len(line)-len(bytes.TrimLeft(line, " "))
	for pos+1 < at && strings.IndexByte("-?:", line[pos]) >= 0 && line[pos+1] == ' ' {
		n = pos
		pos++
		for pos < at && line[pos] == ' ' {
			pos++
		}
	}

	// What stands between the indicators and the header: node properties, after a key and its ':' or not.
	before := bytes.Fields(line[pos:at])
	for len(before) > 0 && strings.IndexByte("&!", before[len(before)-1][0]) >= 0 {
		before = before[:len(before)-1]
	}
	switch {
	case len(before) == 0:
	case bytes.HasSuffix(before[len(before)-1], []byte(":")):
		n = pos
	default:
		return 0, false
	}

	return n, n >= 0
}

// headerAt returns where a block scalar header with no indentation indicator starts on line, or -1: a "|" or ">"
// at the start or after a space, an optional chomping indicator, then nothing but spaces and a comment.
func headerAt(line []byte) int {
	for i, b := range line {
		if (b != '|' && b != '>') || (i > 0 && line[i-1] != ' ' && line[i-1] != '\t') {
			continue
		}
		j := i + 1
		if j < len(line) && (line[j] == '-' || line[j] == '+') {
			j++
		}
		rest := bytes.TrimLeft(line[j:], " \t")
		if len(rest) == 0 || (rest[0] == '#' && j < len(line) && (line[j] == ' ' || line[j] == '\t')) {
			return i
		}
	}

	return -1
}
