// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package hsyaml_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/go-openapi/conformance-suites/yaml/consensus/internal/parsers/hsyaml"
)

// TestTheDriverReadsWithTheLibrarysDefaults checks verdicts, stages and values on documents whose answer the
// library's defaults decide: duplicate keys and cycles refused, keys named as the corpus names them.
func TestTheDriverReadsWithTheLibrarysDefaults(t *testing.T) {
	if !hsyaml.Available() {
		t.Skip("hsyaml-json is not installed: set HSYAML_JSON or put hsyaml-json on PATH")
	}

	r := hsyaml.New(hsyaml.Command())
	defer r.Close()

	for _, tc := range []struct {
		src, verdict, stage, message string
		json                         []string
	}{
		{src: "a: 1\n", verdict: "accept", json: []string{`{"a":1}`}},
		{src: "", verdict: "accept"},
		{src: "{a: 1}\n--- 2\n", verdict: "accept", json: []string{`{"a":1}`, "2"}},
		{src: "1.0: a\n1: b\n~: c\n1e30: d\n", verdict: "accept", json: []string{`{"null":"c","1.0":"a","1e+30":"d","1":"b"}`}},
		{src: "? [a]\n: b\n", verdict: "accept", json: []string{""}},
		{src: "a: [1\n", verdict: "refuse", stage: "parser"},
		{src: "a: *x\n", verdict: "refuse", stage: "composer", message: "anchor not found"},
		{src: "a: 1\na: 2\n", verdict: "refuse", stage: "composer", message: "Duplicate key"},
		{src: "&a [*a]\n", verdict: "refuse", stage: "composer", message: "cycle detected"},
		{src: "!!int foo\n", verdict: "refuse", stage: "loader"},
		{src: "\xe1ue\n", verdict: "refuse", stage: "parser", message: "exception: UTF-8"},
	} {
		got, err := r.Read(context.Background(), []byte(tc.src))
		if err != nil {
			t.Fatalf("%q: %v", tc.src, err)
		}
		if got.Verdict != tc.verdict || got.RefusedBy != tc.stage || !strings.Contains(got.Message, tc.message) ||
			!slices.Equal(got.JSON, tc.json) {
			t.Errorf("%q: got %+v", tc.src, got)
		}
	}
}

// TestAnAcceptedStreamGetsARoundTrip checks that a plain document comes back the same through encodeNode.
func TestAnAcceptedStreamGetsARoundTrip(t *testing.T) {
	if !hsyaml.Available() {
		t.Skip("hsyaml-json is not installed: set HSYAML_JSON or put hsyaml-json on PATH")
	}

	r := hsyaml.New(hsyaml.Command())
	defer r.Close()

	got, err := r.Read(context.Background(), []byte("a: [1, x, .nan]\n--- b\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got.RoundTrip == nil || got.RoundTrip.Result != "same" {
		t.Errorf("got round trip %+v, want same", got.RoundTrip)
	}
}
