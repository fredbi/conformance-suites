// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-openapi/conformance-suites/suite"
)

// storedJSON is the compact JSON corpus the json package embeds.
const storedJSON = "../../../../json/testdata/json-compact.jsonl.gz"

func TestRunWritesTheStoredCompactCorpus(t *testing.T) {
	stored, err := os.ReadFile(storedJSON)
	if err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	if err := run([]string{"-lang", "json"}, &stdout); err != nil {
		t.Fatal(err)
	}

	want, err := suite.Content(stored)
	if err != nil {
		t.Fatal(err)
	}

	got, err := suite.Content(stdout.Bytes())
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(want, got) {
		t.Error("corpus -lang json writes another corpus than the stored compact one")
	}
}

func TestRunWritesTheFileNamedByO(t *testing.T) {
	name := filepath.Join(t.TempDir(), "json-compact.jsonl.gz")

	var stdout bytes.Buffer
	if err := run([]string{"-lang", "json", "-o", name}, &stdout); err != nil {
		t.Fatal(err)
	}

	if stdout.Len() != 0 {
		t.Errorf("wrote %d bytes to stdout", stdout.Len())
	}

	header, _, err := suite.ReadAll(mustOpen(t, name))
	if err != nil {
		t.Fatal(err)
	}

	if header.Tier != "compact" {
		t.Errorf("tier %q", header.Tier)
	}

	entries, err := os.ReadDir(filepath.Dir(name))
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 1 {
		t.Errorf("%d files in the directory, want the corpus alone", len(entries))
	}
}

func TestRunRejectsUnknownFlagValues(t *testing.T) {
	for _, args := range [][]string{
		{"-lang", "toml"},
		{"-tier", "huge"},
		{"-lang", "json", "-tier", "huge"},
		{"extra"},
	} {
		if err := run(args, &bytes.Buffer{}); err == nil {
			t.Errorf("run(%q) returned no error", args)
		}
	}
}

func mustOpen(t *testing.T, name string) *os.File {
	t.Helper()

	f, err := os.Open(name)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = f.Close() })

	return f
}
