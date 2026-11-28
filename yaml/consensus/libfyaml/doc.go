// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package libfyaml reads a document with libfyaml's Python binding and returns the value of each document as JSON.
//
// libfyaml is a YAML 1.2 implementation in C.
// [Load] reads src under YAML 1.2 with the binding's loads_all, and writes each document with json_dumps:
// "1.0: a" gives {"1.0": "a"}. Under 1.2 "<<" is an ordinary key, so "<<: {x: 1}" gives {"<<": {"x": 1}}.
//
// # Usage
//
// Install the binding with hack/conformance/install-libfyaml.sh, which puts it under [Home].
// Call [Available] first, and skip when it returns false:
//
//	if !libfyaml.Available() {
//		t.Skip("libfyaml is not installed")
//	}
//	docs, err := libfyaml.Load(src)
//
// Each call to [Load] starts one python3 process.
// To run a whole corpus, use the consensus command in yaml/consensus/cmd/consensus.
//
// # Read the error
//
// [Load] fails in two places, and the error holds what the binding wrote, so you can tell them apart.
// A message with a position comes from the C parser, which rejects the document:
//
//	{[a\nb]: 1}      <memory-...>:2:3: error: missing comma in flow mapping
//
// A Python traceback with no position comes from the binding, after a clean parse:
//
//	{[a, b]: 1}      TypeError: unhashable type: 'sequence'
//	{a: !!bool &x}   ValueError: Failed to parse YAML/JSON
//
// Both of the last two documents are well-formed YAML. A Python dict cannot hold a sequence as a key,
// and no boolean can be built from an empty node.
// Ask [github.com/go-openapi/conformance-suites/yaml/consensus/perlref] when the question is syntax:
// it builds no value, so it cannot fail this way.
//
// # Known limitations
//
// The binding keeps the last value of a key written twice instead of rejecting the document: "{a: 1, a}" gives
// {"a": null}. It does not apply the merge key, even under an explicit !!merge tag.
//
// The consensus command takes libfyaml's verdict from fy-tool's event stream and only the value from the binding,
// so the consensus report can count as accepted a document that [Load] fails on.
// The report lists each known departure:
// https://go-openapi.github.io/conformance-suites/reference/consensus/
package libfyaml
