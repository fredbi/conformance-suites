// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yamlbuild

import (
	"strings"
	"testing"

	yamloracle "github.com/go-openapi/conformance-suites/yaml"
)

func TestACuratedVerdictTheRecognizerDoesNotGiveFailsTheBuild(t *testing.T) {
	_, err := curatedCases([]byte(`{"cases": [
		{"name": "a", "src": "key: [a,\n\t b]\n", "wellFormed": true, "because": "a wrong derivation", "from": "a test"}
	]}`), yamloracle.NewRecognizer(4096))
	if err == nil || !strings.Contains(err.Error(), "a wrong derivation") {
		t.Errorf("got %v, want an error holding the derivation", err)
	}
}

func TestACuratedCaseKeepsItsTagsMeaningAndProvenance(t *testing.T) {
	cases, err := curatedCases([]byte(`{"cases": [
		{"name": "a", "src": "\ufeff[a,\n\tb]\n", "wellFormed": true, "tags": ["separation/tab"],
		 "means": ["a", "b"], "because": "derived", "from": "a test"}
	]}`), yamloracle.NewRecognizer(4096))
	if err != nil {
		t.Fatal(err)
	}

	c := cases[0]
	if c.Name != "curated/a" || c.Origin.Mutation != "curated" || c.Origin.From != "a test" || c.Because != "derived" {
		t.Errorf("case: %+v", c)
	}

	if strings.Join(c.Tags, " ") != "encoding/bom separation/tab" {
		t.Errorf("tags %v, want the byte order mark and the tab", c.Tags)
	}

	if c.Meaning == nil || c.Meaning.Under != Reading || string(c.Meaning.JSON) != `["a","b"]` {
		t.Errorf("meaning %+v", c.Meaning)
	}
}
