// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package perlref

import "github.com/go-openapi/conformance-suites/yaml/consensus/internal/parsers/perlref"

// Available reports whether the reference parser is installed under [Home].
func Available() bool { return perlref.Available() }

// Events runs src through the reference parser and returns its events, one line per event.
//
// ok is false when the parser rejects the document. events then holds what the parser wrote before it stopped,
// which shows where the document stops being YAML.
// err is not nil only when the parser could not be run, as when it is not installed.
func Events(src []byte) (events []string, ok bool, err error) { return perlref.Events(src) }

// Home returns the directory hack/conformance/install-reference-parser.sh installs the parser into.
//
// It is REFPARSER_HOME when set, and go-openapi/yaml-reference-parser under the user's cache directory otherwise.
// The install script reads the same variable.
func Home() string { return perlref.Home() }
