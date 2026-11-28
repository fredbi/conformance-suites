// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package jsoncorpus

import (
	"errors"
	"strings"
	"testing"
)

func TestTheCuratedCasesAgreeWithTheRecognizer(t *testing.T) {
	if _, err := Curated(); err != nil {
		t.Fatal(err)
	}
}

func TestACuratedVerdictTheRecognizerDoesNotGiveFailsTheBuild(t *testing.T) {
	_, err := curatedCases([]byte(`{"cases": [
		{"name": "a", "src": "[1,]", "wellFormed": true, "because": "a wrong derivation", "from": "a test"}
	]}`))
	if err == nil || !strings.Contains(err.Error(), "a wrong derivation") {
		t.Errorf("got %v, want an error holding the derivation", err)
	}
}

func TestACuratedCaseWithAMeaningFailsTheBuild(t *testing.T) {
	_, err := curatedCases([]byte(`{"cases": [
		{"name": "a", "src": "[1]", "wellFormed": true, "means": [1], "because": "b", "from": "a test"}
	]}`))
	if !errors.Is(err, errNoMeanings) {
		t.Errorf("got %v, want %v", err, errNoMeanings)
	}
}

func TestACuratedCaseKeepsItsEncodingTagsAndProvenance(t *testing.T) {
	cases, err := curatedCases([]byte(`{"cases": [
		{"name": "a", "src": "\ufeff[1]", "wellFormed": true, "because": "derived", "from": "a test"}
	]}`))
	if err != nil {
		t.Fatal(err)
	}

	c := cases[0]
	if c.Name != "curated/a" || c.Origin.Mutation != "curated" || c.Origin.From != "a test" || c.Because != "derived" {
		t.Errorf("case: %+v", c)
	}

	if strings.Join(c.Tags, " ") != "encoding/bom" {
		t.Errorf("tags %v, want the byte order mark", c.Tags)
	}
}
