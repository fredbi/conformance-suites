// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package goyaml reads a document with go.yaml.in/yaml/v3 and returns the value of each document.
//
// The consensus report lists this parser as yaml.v3. The package does not use github.com/go-openapi/go-yaml,
// which the report lists as go-yaml.
//
// [Load] decodes each document into any with yaml.NewDecoder, and keeps the Go type of each key:
// "1.0: a" gives a map with the float64 key 1. [LoadJSON] writes the same values as JSON, one string per document,
// to compare with libfyaml.Load. It returns [ErrNotJSON] when JSON cannot write what came back, as for that map.
//
// # Usage
//
// The package needs nothing installed. Call [Load] for the Go values, or [LoadJSON] to compare with another parser:
//
//	docs, err := goyaml.LoadJSON(src)
//	if errors.Is(err, goyaml.ErrNotJSON) {
//		// yaml.v3 read the document, and JSON has no form for its value.
//	}
//
// # Read the error
//
// [Load] builds values as it reads, so it fails in two places. Most messages from the parser, which rejects the
// document, start with "yaml: line N:":
//
//	{[a\nb]: 1}      yaml: line 1: did not find expected ',' or '}'
//
// Messages from the loader, after a clean parse, name the Go value or the tag it could not build:
//
//	{[a, b]: 1}      yaml: invalid map key: []interface {}{"a", "b"}
//	{a: !!bool &x}   yaml: cannot decode !!null `` as a !!bool
//
// Both of the last two documents are well-formed YAML: a Go map cannot use a slice as a key,
// and no boolean can be built from an empty node.
// Ask [github.com/go-openapi/conformance-suites/yaml/consensus/perlref] when the question is syntax.
//
// # Known limitations
//
// yaml.v3's scanner and parser are a port of libyaml, a YAML 1.1 parser, and keep several of its limits.
// It rejects a %YAML 1.2 directive, accepting only 1.1, and it applies the 1.1 merge key: "<<: {x: 1}" gives
// {"x": 1}. The consensus report lists each known departure:
// https://go-openapi.github.io/conformance-suites/reference/consensus/
package goyaml
