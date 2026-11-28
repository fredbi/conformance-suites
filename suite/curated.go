// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package suite

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/go-openapi/conformance-suites/stance"
)

// Curated is one case written by hand, as [ReadCurated] returns it.
//
// A curated case comes from outside the generators: a parser's own tests or a fuzzer find a small document worth
// keeping, and nobody changes a generator to produce it. The build adds it to the corpus beside the enumerated shapes,
// and takes [Case.WellFormed] from its recognizer as for every other case.
// [Curated.WellFormed] is the verdict derived by hand, which the build checks against the recognizer's.
type Curated struct {
	// Name identifies the case. The build prefixes it with "curated/".
	Name string
	// Src is the document.
	Src []byte
	// WellFormed is the verdict derived by hand from the grammar's productions.
	WellFormed bool
	// VerdictAt is a stage name, "parse" when the file leaves it out.
	VerdictAt string
	// Tags are the implementation-defined properties the document exhibits, each one in the language's vocabulary.
	Tags []string
	// Means is the value the document denotes under the corpus's default reading, as compact JSON.
	// Nil when the file states none.
	Means json.RawMessage
	// Because is the derivation: the productions and the section of the specification that give the verdict.
	Because string
	// From is where the case came from: "go-yaml defect 223", "go-yaml FuzzScanner".
	From string
}

// curatedFile is the file's layout, kept apart from [Curated] so the file can spell the source two ways.
type curatedFile struct {
	Cases []curatedEntry `json:"cases"`
}

type curatedEntry struct {
	Name       string          `json:"name"`
	Src        *string         `json:"src"`
	SrcBase64  []byte          `json:"srcBase64"`
	WellFormed *bool           `json:"wellFormed"`
	VerdictAt  string          `json:"verdictAt"`
	Tags       []string        `json:"tags"`
	Means      json.RawMessage `json:"means"`
	Because    string          `json:"because"`
	From       string          `json:"from"`
}

// ReadCurated reads a file of curated cases and checks each entry against the language's vocabulary.
//
// The file is one JSON object with a "cases" array. Each entry carries:
//
//   - "name", unique in the file;
//   - "src", the document as a JSON string, or "srcBase64" for bytes that are not UTF-8, never both;
//   - "wellFormed", the verdict derived by hand;
//   - "verdictAt", optional: "parse", "compose" or "construct";
//   - "tags", optional, each one placed by vocabulary;
//   - "means", optional, a JSON value, only on a well-formed document;
//   - "because", the derivation;
//   - "from", where the case came from.
//
// ReadCurated returns an error for an unknown field, a missing required field, a duplicate name, a tag the vocabulary
// does not place, and anything after the object.
// The error names the entry, so a hand edit that breaks the file is found by the build.
func ReadCurated(data []byte, vocabulary stance.Vocabulary) ([]Curated, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()

	var file curatedFile
	if err := dec.Decode(&file); err != nil {
		return nil, fmt.Errorf("suite: reading the curated cases: %w", err)
	}

	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("suite: reading the curated cases: data after the object")
	}

	out := make([]Curated, 0, len(file.Cases))
	seen := make(map[string]bool, len(file.Cases))

	for i, e := range file.Cases {
		c, err := e.curated(vocabulary)
		if err != nil {
			return nil, fmt.Errorf("suite: curated case %d %q: %w", i, e.Name, err)
		}

		if seen[c.Name] {
			return nil, fmt.Errorf("suite: curated case %d %q: the name is already used", i, e.Name)
		}

		seen[c.Name] = true
		out = append(out, c)
	}

	return out, nil
}

func (e curatedEntry) curated(vocabulary stance.Vocabulary) (Curated, error) {
	switch {
	case e.Name == "":
		return Curated{}, errors.New("no name")
	case e.Src == nil && e.SrcBase64 == nil:
		return Curated{}, errors.New("no src and no srcBase64")
	case e.Src != nil && e.SrcBase64 != nil:
		return Curated{}, errors.New("both src and srcBase64")
	case e.WellFormed == nil:
		return Curated{}, errors.New("no wellFormed")
	case strings.TrimSpace(e.Because) == "":
		return Curated{}, errors.New("no because")
	case strings.TrimSpace(e.From) == "":
		return Curated{}, errors.New("no from")
	case e.Means != nil && !*e.WellFormed:
		return Curated{}, errors.New("means on a document that is not well-formed")
	}

	switch e.VerdictAt {
	case "", stance.Parse.String(), stance.Compose.String(), stance.Construct.String():
	default:
		return Curated{}, fmt.Errorf("verdictAt %q is not a stage", e.VerdictAt)
	}

	for _, tag := range e.Tags {
		if _, ok := vocabulary.Of(stance.Tag(tag)); !ok {
			return Curated{}, fmt.Errorf("tag %q is not in the vocabulary", tag)
		}
	}

	c := Curated{
		Name:       e.Name,
		Src:        e.SrcBase64,
		WellFormed: *e.WellFormed,
		VerdictAt:  e.VerdictAt,
		Tags:       slices.Clone(e.Tags),
		Because:    e.Because,
		From:       e.From,
	}

	if e.Src != nil {
		c.Src = []byte(*e.Src)
	}

	if e.Means != nil {
		var compact bytes.Buffer
		if err := json.Compact(&compact, e.Means); err != nil {
			return Curated{}, fmt.Errorf("means: %w", err)
		}

		c.Means = compact.Bytes()
	}

	return c, nil
}
