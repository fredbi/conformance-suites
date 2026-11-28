// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package suite_test

import (
	"strings"
	"testing"

	"github.com/go-openapi/conformance-suites/stance"
	"github.com/go-openapi/conformance-suites/suite"
)

var curatedVocabulary = stance.Vocabulary{"separation/tab": stance.Parse}

func TestReadCuratedReadsEveryField(t *testing.T) {
	got, err := suite.ReadCurated([]byte(`{"cases": [
		{"name": "a", "src": "[a,\n\tb]\n", "wellFormed": true, "verdictAt": "compose",
		 "tags": ["separation/tab"], "means": [ "a", "b" ], "because": "derived", "from": "a fuzzer"},
		{"name": "b", "srcBase64": "/w==", "wellFormed": false, "because": "not UTF-8", "from": "a test"},
		{"name": "c", "src": "", "wellFormed": true, "because": "empty", "from": "a test"}
	]}`), curatedVocabulary)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 3 {
		t.Fatalf("read %d cases, want 3", len(got))
	}

	a := got[0]
	if string(a.Src) != "[a,\n\tb]\n" || !a.WellFormed || a.VerdictAt != "compose" ||
		len(a.Tags) != 1 || a.Tags[0] != "separation/tab" ||
		string(a.Means) != `["a","b"]` || a.Because != "derived" || a.From != "a fuzzer" {
		t.Errorf("case a: %+v", a)
	}

	if b := got[1]; string(b.Src) != "\xff" || b.WellFormed {
		t.Errorf("case b: %+v", b)
	}

	if c := got[2]; c.Src == nil || len(c.Src) != 0 {
		t.Errorf("case c: src %q, want an empty document", c.Src)
	}
}

func TestReadCuratedRejectsABadEntry(t *testing.T) {
	const ok = `"name": "a", "src": "x", "wellFormed": true, "because": "b", "from": "f"`

	for _, tc := range []struct {
		name, file, want string
	}{
		{"unknown field", `{"cases": [{` + ok + `, "verdict": true}]}`, "unknown field"},
		{"duplicate name", `{"cases": [{` + ok + `}, {` + ok + `}]}`, "already used"},
		{"no name", `{"cases": [{"src": "x", "wellFormed": true, "because": "b", "from": "f"}]}`, "no name"},
		{"no source", `{"cases": [{"name": "a", "wellFormed": true, "because": "b", "from": "f"}]}`, "no src"},
		{"two sources", `{"cases": [{` + ok + `, "srcBase64": "eA=="}]}`, "both src and srcBase64"},
		{"no verdict", `{"cases": [{"name": "a", "src": "x", "because": "b", "from": "f"}]}`, "no wellFormed"},
		{"no derivation", `{"cases": [{"name": "a", "src": "x", "wellFormed": true, "because": " ", "from": "f"}]}`, "no because"},
		{"no provenance", `{"cases": [{"name": "a", "src": "x", "wellFormed": true, "because": "b"}]}`, "no from"},
		{"not a stage", `{"cases": [{` + ok + `, "verdictAt": "load"}]}`, "not a stage"},
		{"unknown tag", `{"cases": [{` + ok + `, "tags": ["indentation/tab"]}]}`, "not in the vocabulary"},
		{
			"meaning of an invalid document",
			`{"cases": [{"name": "a", "src": "x", "wellFormed": false, "means": 1, "because": "b", "from": "f"}]}`,
			"not well-formed",
		},
		{"data after the object", `{"cases": []} {}`, "data after the object"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := suite.ReadCurated([]byte(tc.file), curatedVocabulary)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("got %v, want an error containing %q", err, tc.want)
			}
		})
	}
}
