// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package perlref_test

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/go-openapi/conformance-suites/yaml/consensus/internal/parsers/perlref"
)

// TestOneProcessAnswersAsAProcessPerDocument checks the batch script against the reference parser's own command.
//
// Both answers are compared as the results file stores them, after JSON: a code point past U+10FFFF comes back from
// the command as Perl's own bytes, which are not UTF-8, and JSON writes each as U+FFFD.
func TestOneProcessAnswersAsAProcessPerDocument(t *testing.T) {
	if !perlref.Available() {
		t.Skip("the reference parser is not installed: run hack/conformance/install-reference-parser.sh")
	}

	p := perlref.New(perlref.Home())
	defer p.Close()

	for _, src := range []string{"a: 1\n", "", "[", "- a\n- b\n", "--- !!str\n...\n", "k: \"\\U00110023\"\n"} {
		wantEvents, wantOK, err := perlref.Events([]byte(src))
		if err != nil {
			t.Fatalf("%q: %v", src, err)
		}
		events, ok, _, err := p.Events(context.Background(), []byte(src))
		if err != nil {
			t.Fatalf("%q: %v", src, err)
		}
		if wantEvents = viaJSON(t, wantEvents); ok != wantOK || !slices.Equal(events, wantEvents) {
			t.Errorf("%q: got %v %q, want %v %q", src, ok, events, wantOK, wantEvents)
		}
	}
}

// TestARefusalCarriesTheParsersMessage checks that a refusal keeps the parser's message, without the place in the
// parser's own source that Perl appends.
func TestARefusalCarriesTheParsersMessage(t *testing.T) {
	if !perlref.Available() {
		t.Skip("the reference parser is not installed: run hack/conformance/install-reference-parser.sh")
	}

	p := perlref.New(perlref.Home())
	defer p.Close()

	for src, want := range map[string]string{
		"a: [1\n":                        "Parser finished before end of input",
		"%YAML 1.2\n%YAML 1.2\n---\na\n": "Multiple %YAML directives not allowed",
		"a: 1\n":                         "",
	} {
		_, _, msg, err := p.Events(context.Background(), []byte(src))
		if err != nil {
			t.Fatalf("%q: %v", src, err)
		}
		if msg != want {
			t.Errorf("%q: got message %q, want %q", src, msg, want)
		}
	}
}

func viaJSON(t *testing.T, events []string) []string {
	t.Helper()
	b, err := json.Marshal(events)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}

	return out
}
