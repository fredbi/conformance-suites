// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yamlbuild

import (
	"fmt"
	"slices"
	"unicode/utf8"

	"github.com/go-openapi/conformance-suites/suite"
	yamloracle "github.com/go-openapi/conformance-suites/yaml"

	_ "embed"
)

// curatedJSON holds the cases written by hand, in the layout [suite.ReadCurated] reads.
//
// Add a case by appending an entry and regenerating the compact corpus.
//
//go:embed curated.json
var curatedJSON []byte

// Curated turns the cases in curated.json into corpus cases, named "curated/" and the entry's name.
//
// Each case takes [suite.Case.WellFormed] from the recognizer.
// Curated returns an error when an entry's hand verdict differs from the recognizer's,
// with the entry's derivation in the message: fix the derivation or the grammar, and the corpus keeps one verdict.
func Curated() ([]suite.Case, error) {
	return curatedCases(curatedJSON, yamloracle.NewRecognizer(4096))
}

func curatedCases(data []byte, rec *yamloracle.Recognizer) ([]suite.Case, error) {
	entries, err := suite.ReadCurated(data, Vocabulary())
	if err != nil {
		return nil, err
	}

	out := make([]suite.Case, 0, len(entries))

	for i, e := range entries {
		wellFormed := rec.Stream(e.Src).OK
		if wellFormed != e.WellFormed {
			return nil, fmt.Errorf("curated case %q: the recognizer gives wellFormed %t and the entry %t, because %s",
				e.Name, wellFormed, e.WellFormed, e.Because)
		}

		c := suite.Case{
			Name:       "curated/" + e.Name,
			Src:        e.Src,
			WellFormed: wellFormed,
			VerdictAt:  e.VerdictAt,
			Opaque:     !utf8.Valid(e.Src),
			Tags:       mergeTags(encodingTags(e.Src), e.Tags),
			Because:    e.Because,
			Origin:     suite.Origin{Document: i, Mutation: "curated", From: e.From},
		}

		if e.Means != nil {
			c.Meaning = &suite.Meaning{Under: Reading, JSON: e.Means}
		}

		out = append(out, c)
	}

	return out, nil
}

// mergeTags returns the tags in both lists once each.
func mergeTags(found, written []string) []string {
	out := slices.Clone(found)

	for _, tag := range written {
		if !slices.Contains(out, tag) {
			out = append(out, tag)
		}
	}

	return out
}
