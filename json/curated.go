// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package jsoncorpus

import (
	"errors"
	"fmt"
	"slices"

	"github.com/go-openapi/conformance-suites/suite"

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
// Each case takes its verdict and its encoding tags from [Describe].
// Curated returns an error when an entry's hand verdict differs from the recognizer's,
// with the entry's derivation in the message: fix the derivation or the grammar, and the corpus keeps one verdict.
// It also returns an error for an entry with "means": the JSON corpus states no meanings.
func Curated() ([]suite.Case, error) {
	return curatedCases(curatedJSON)
}

func curatedCases(data []byte) ([]suite.Case, error) {
	entries, err := suite.ReadCurated(data, Vocabulary())
	if err != nil {
		return nil, err
	}

	out := make([]suite.Case, 0, len(entries))

	for i, e := range entries {
		if e.Means != nil {
			return nil, fmt.Errorf("curated case %q: %w", e.Name, errNoMeanings)
		}

		doc := Describe(e.Name, e.Src)
		if doc.WellFormed != e.WellFormed {
			return nil, fmt.Errorf("curated case %q: the recognizer gives wellFormed %t and the entry %t, because %s",
				e.Name, doc.WellFormed, e.WellFormed, e.Because)
		}

		tags := tagNames(doc.Tags)
		for _, tag := range e.Tags {
			if !slices.Contains(tags, tag) {
				tags = append(tags, tag)
			}
		}

		out = append(out, suite.Case{
			Name:       "curated/" + e.Name,
			Src:        doc.Src,
			WellFormed: doc.WellFormed,
			Opaque:     doc.Opaque,
			Tags:       tags,
			VerdictAt:  e.VerdictAt,
			Because:    e.Because,
			Origin:     suite.Origin{Document: i, Mutation: "curated", From: e.From},
		})
	}

	return out, nil
}

var errNoMeanings = errors.New("the JSON corpus states no meanings")
