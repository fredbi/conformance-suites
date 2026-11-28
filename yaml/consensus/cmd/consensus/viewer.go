// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// The report shows its cases through one page, case.html, and viewer.js, instead of a page per case. Each case is an
// entry in a shard, cases/<xx>.js, where xx is the first two hex digits of the case's [judged.Short]; case.html#<short>
// loads the shard and renders the entry. cases/meta.js names the parsers and the columns of the per-parser table.
//
// A shard is a script, not a JSON file fetched: a report opened from disk still works, where browsers refuse fetch.
//
// An entry holds what the page shows, not the answers it comes from: text, statuses and links. The viewer knows facts,
// answer groups and rows of cells, and nothing of YAML, so a report on another grammar can reuse it.
//
// Statuses and facts repeat across thousands of cases, so meta.js lists each once and an entry names it by its index:
// a cell that is only a status is a number, and so is a fact.

// viewerMeta is what every case shares.
type viewerMeta struct {
	Title   string   `json:"title"`
	Sources []string `json:"sources"`
	Columns []string `json:"columns"`
	// Statuses lists each status a cell names, as [status] or [status, label] when the label differs.
	Statuses [][]string `json:"statuses"`
	// Facts lists each fact an entry names by its index.
	Facts []viewerFact `json:"facts"`
}

// interner gives each distinct status and fact its index in [viewerMeta].
type interner struct {
	meta     *viewerMeta
	statuses map[string]int
	facts    map[viewerFact]int
}

func newInterner(meta *viewerMeta) *interner {
	return &interner{meta: meta, statuses: map[string]int{}, facts: map[viewerFact]int{}}
}

// status returns the index of status, shown as label.
func (in *interner) status(status, label string) int {
	key := status + "\x00" + label
	if i, ok := in.statuses[key]; ok {
		return i
	}
	entry := []string{status}
	if label != status {
		entry = append(entry, label)
	}
	in.meta.Statuses = append(in.meta.Statuses, entry)
	in.statuses[key] = len(in.meta.Statuses) - 1

	return in.statuses[key]
}

// fact returns the index of f.
func (in *interner) fact(f viewerFact) int {
	if i, ok := in.facts[f]; ok {
		return i
	}
	in.meta.Facts = append(in.meta.Facts, f)
	in.facts[f] = len(in.meta.Facts) - 1

	return in.facts[f]
}

// viewerCase is one case as the viewer shows it.
type viewerCase struct {
	Name string `json:"name"`
	Sub  string `json:"sub,omitempty"`
	Doc  string `json:"doc"`
	// Facts are indexes into [viewerMeta.Facts], or a fact of the case's own, such as its stated meaning.
	Facts  []any         `json:"facts"`
	Groups []viewerGroup `json:"groups"`
	// Rows has one row per source, in the order of [viewerMeta.Sources], and a cell per column.
	Rows [][]viewerCell `json:"rows"`
}

// viewerFact is one line of the corpus table: a key, linked when Href is set, a value, and a muted remark.
type viewerFact struct {
	K    string `json:"k"`
	Href string `json:"href,omitempty"`
	V    string `json:"v,omitempty"`
	M    string `json:"m,omitempty"`
	// Code shows V as code.
	Code bool `json:"code,omitempty"`
}

// viewerGroup is one question's answer groups.
type viewerGroup struct {
	Q     string         `json:"q"`
	Split bool           `json:"split,omitempty"`
	G     []viewerAnswer `json:"g,omitempty"`
}

// viewerAnswer is one answer and the sources that gave it.
type viewerAnswer struct {
	S []string `json:"s"`
	A string   `json:"a"`
}

// viewerCell is a status, the index S of one of [viewerMeta.Statuses], or a text T, whose newlines break lines. M is a
// muted remark after it, D a folded detail. A cell with a status alone is written as the index.
type viewerCell struct {
	S *int           `json:"s,omitempty"`
	T string         `json:"t,omitempty"`
	M string         `json:"m,omitempty"`
	D *viewerDetails `json:"d,omitempty"`
}

// MarshalJSON writes a cell holding a status alone as its index.
func (c viewerCell) MarshalJSON() ([]byte, error) {
	if c.S != nil && c.T == "" && c.M == "" && c.D == nil {
		return strconv.AppendInt(nil, int64(*c.S), 10), nil
	}
	type plain viewerCell

	return json.Marshal(plain(c))
}

// UnmarshalJSON reads a cell written by [viewerCell.MarshalJSON].
func (c *viewerCell) UnmarshalJSON(b []byte) error {
	var n int
	if err := json.Unmarshal(b, &n); err == nil {
		*c = viewerCell{S: &n}

		return nil
	}
	type plain viewerCell

	return json.Unmarshal(b, (*plain)(c))
}

// viewerDetails is a folded part of a cell: a summary line, then paragraphs, muted labels and preformatted text.
type viewerDetails struct {
	Sum   string       `json:"sum"`
	Parts []viewerPart `json:"parts"`
}

type viewerPart struct {
	P   string `json:"p,omitempty"`
	M   string `json:"m,omitempty"`
	Pre string `json:"pre,omitempty"`
}

// caseEntry builds the viewer's entry for one case.
func caseEntry(c judged, h head, questions []question, in *interner) viewerCase {
	e := viewerCase{Name: c.Name, Sub: "sha256 " + c.SHA, Doc: document(c.Src)}

	grammar := viewerFact{K: "grammar", V: "invalid"}
	if c.WellFormed {
		grammar.V = "valid"
	}
	if c.Opaque {
		grammar.V += " (opaque bytes)"
	}
	if c.WellFormed && c.VerdictAt != "" {
		grammar.M = ", vouched for up to " + c.VerdictAt
	}
	e.Facts = append(e.Facts, in.fact(grammar))

	rules := tagRules(h.Corpus.Vocabulary, c.Tags)
	for _, r := range rules {
		f := viewerFact{K: r.Tag, Href: "tag/" + pageName(r.Tag) + ".html"}
		switch r.Settled {
		case "reject":
			f.V = "reject from " + r.Stage + " on"
		case "accept":
			f.V = "accept from " + r.Stage + " on"
		default:
			f.V = "open from " + r.Stage + " on: each parser's stance decides"
		}
		if r.Because != "" {
			f.M = ", " + r.Because
		}
		e.Facts = append(e.Facts, in.fact(f))
	}
	if len(rules) == 0 {
		e.Facts = append(e.Facts, in.fact(viewerFact{K: "tags", V: "none"}))
	}
	// A case's features are nearly always its own combination: shared, the line would only grow meta.js.
	if len(c.Features) == 0 {
		e.Facts = append(e.Facts, in.fact(viewerFact{K: "features", V: "none"}))
	} else {
		e.Facts = append(e.Facts, viewerFact{K: "features", V: strings.Join(c.Features, " ")})
	}
	under := "none stated"
	if c.Meaning != nil {
		under = c.Meaning.Under
	}
	e.Facts = append(e.Facts, viewerFact{K: "meaning (" + under + ")", V: meaningOf(c), Code: true})
	// A curated case's derivation and provenance are its own: shared, the lines would only grow meta.js.
	if c.From != "" {
		e.Facts = append(e.Facts, viewerFact{K: "curated from", Href: "curated.html", V: c.From})
	}
	if c.Because != "" {
		e.Facts = append(e.Facts, viewerFact{K: "derivation", V: c.Because})
	}

	for _, q := range questions {
		g := viewerGroup{Q: q.ID, Split: c.Split[q.ID]}
		for _, a := range c.Groups[q.ID] {
			g.G = append(g.G, viewerAnswer{S: a.Sources, A: a.Answer})
		}
		e.Groups = append(e.Groups, g)
	}

	for i := range h.Sources {
		e.Rows = append(e.Rows, sourceRow(c, i, in))
	}

	return e
}

// sourceRow is one source's row of the per-parser table: verdict, value, round trip, reason, message.
//
// The verdict's status says whether the parser accepted; the cell adds the stage that refused, when one did.
func sourceRow(c judged, i int, in *interner) []viewerCell {
	a := c.Answers[i]
	status := func(s, label string) *int {
		n := in.status(s, label)

		return &n
	}

	verdict := c.Status["verdict"][i]
	vc := viewerCell{S: status(verdict, statusLabel(verdict))}
	if a.RefusedBy != "" {
		vc.M = "by the " + string(a.RefusedBy)
	}

	rt := viewerCell{S: status(c.Status["roundtrip"][i], c.Status["roundtrip"][i])}
	if c.TripWhy[i] != nil && a.RoundTrip != nil {
		rt.M = string(a.RoundTrip.Result)
	}
	if t := a.RoundTrip; t != nil && (t.YAML != "" || t.Message != "") {
		d := &viewerDetails{Sum: "document " + strconv.Itoa(t.Doc)}
		if t.Message != "" {
			d.Parts = append(d.Parts, viewerPart{P: t.Message})
		}
		if t.YAML != "" {
			d.Parts = append(d.Parts, viewerPart{M: "written", Pre: t.YAML})
		}
		if t.Again != "" {
			d.Parts = append(d.Parts, viewerPart{M: "read back", Pre: t.Again})
		}
		rt.D = d
	}

	var why []string
	if r := c.Why[i]; r != nil {
		why = append(why, r.Text)
	}
	if r := c.ValueWhy[i]; r != nil {
		why = append(why, "value: "+r.Text)
	}
	if r := c.TripWhy[i]; r != nil {
		why = append(why, "round trip: "+r.Text)
	}

	return []viewerCell{
		vc,
		{S: status(c.Status["value"][i], c.Status["value"][i])},
		rt,
		{T: strings.Join(why, "\n")},
		{T: a.Message},
	}
}

// meaningOf is the corpus's stated meaning of a case, as JSON.
func meaningOf(c judged) string {
	switch {
	case c.Meaning == nil:
		return ""
	case c.Meaning.Cyclic:
		return "(cyclic: no JSON form)"
	default:
		return string(c.Meaning.JSON)
	}
}

// writeCases writes cases/meta.js and a shard per first two hex digits of the cases' short names.
func writeCases(dir string, h head, questions []question, cases []judged) error {
	out := filepath.Join(dir, "cases")
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}

	meta := viewerMeta{Title: "YAML consensus", Columns: []string{"verdict", "value", "round trip", "reason", "message"}}
	for _, s := range h.Sources {
		meta.Sources = append(meta.Sources, s.ID)
	}
	in := newInterner(&meta)

	shards := map[string]map[string]viewerCase{}
	for _, c := range cases {
		id := c.Short()
		key := id[:2]
		if shards[key] == nil {
			shards[key] = map[string]viewerCase{}
		}
		if _, done := shards[key][id]; !done {
			shards[key][id] = caseEntry(c, h, questions, in)
		}
	}
	keys := make([]string, 0, len(shards))
	for k := range shards {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		if err := writeScript(filepath.Join(out, k+".js"), "consensusViewer.shard(%s);\n", shards[k]); err != nil {
			return err
		}
	}

	// The entries are built first: they fill the lists of statuses and facts.
	return writeScript(filepath.Join(out, "meta.js"), "consensusViewer.setMeta(%s);\n", meta)
}

// writeScript writes v as JSON into format, at path. encoding/json escapes <, > and &, so no value can end the script.
func writeScript(path, format string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}

	return os.WriteFile(path, fmt.Appendf(nil, format, b), 0o644) //nolint:gosec // a report is for reading
}
