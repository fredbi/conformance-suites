// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package perlref runs the Perl build of the YAML reference parser and returns its event stream.
//
// The reference parser, yaml/yaml-reference-parser, is generated from the grammar of the YAML 1.2 specification.
// [Events] returns its events in the YAML Test Suite's test.event form, one line per event.
// It applies no schema and builds no value: "1.0: a" gives "+STR", "+DOC", "+MAP", "=VAL :1.0", "=VAL :a", "-MAP",
// "-DOC" and "-STR", and "=VAL :1.0" keeps the text written.
//
// Use it to ask whether a document is YAML, and what its nodes are: the structure, anchors, aliases, tags and the
// text of each scalar. Ask [github.com/go-openapi/conformance-suites/yaml/consensus/libfyaml] or
// [github.com/go-openapi/conformance-suites/yaml/consensus/goyaml] what a document's values are.
//
// # Usage
//
// Install the parser with hack/conformance/install-reference-parser.sh, which puts it under [Home].
// Call [Available] first, and skip when it returns false:
//
//	if !perlref.Available() {
//		t.Skip("the reference parser is not installed")
//	}
//	events, ok, err := perlref.Events(src)
//
// Each call to [Events] starts one perl process.
// To run a whole corpus, use the consensus command in yaml/consensus/cmd/consensus,
// which sends many documents to each perl process it starts.
//
// # Known limitations
//
// The reference parser departs from the specification in places. It takes a lone CR as a line break in some places
// and not in others, and it takes a line outdented below a block scalar's indentation as content: "- - >-\nx\n" is
// accepted. Nearly every refusal gives the same message, "Parser finished before end of input", with no position.
//
// Do not take its answer alone as proof that a document is valid or invalid: check it against libfyaml and yaml.v3.
// The consensus report lists each known departure with an example:
// https://go-openapi.github.io/conformance-suites/reference/consensus/
package perlref
