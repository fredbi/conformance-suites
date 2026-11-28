// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yamlbuild_test

import (
	"strings"
	"testing"

	yamlembed "github.com/go-openapi/conformance-suites/yaml/corpus"
	"github.com/go-openapi/conformance-suites/yaml/yamlgen/yamlbuild"
)

// TestTheCuratedCasesAgreeWithTheRecognizer fails when an entry in curated.json carries a hand verdict the recognizer
// does not give. The message holds the entry's derivation.
func TestTheCuratedCasesAgreeWithTheRecognizer(t *testing.T) {
	if _, err := yamlbuild.Curated(); err != nil {
		t.Fatal(err)
	}
}

// TestTheCuratedCasesSurviveMinimizing checks that the compact corpus holds every curated case.
func TestTheCuratedCasesSurviveMinimizing(t *testing.T) {
	want, err := yamlbuild.Curated()
	if err != nil {
		t.Fatal(err)
	}

	_, cases, err := yamlembed.CompactSuite()
	if err != nil {
		t.Fatal(err)
	}

	var found int

	for _, c := range cases {
		if strings.HasPrefix(c.Name, "curated/") {
			found++
		}
	}

	if found != len(want) {
		t.Errorf("%d of %d curated cases are in the corpus", found, len(want))
	}
}
