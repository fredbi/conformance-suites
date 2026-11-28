// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package hsyaml reads documents with HsYAML, the Haskell YAML 1.2 library, through the hsyaml-json program.
//
// hsyaml-json lives in its own directory, hsyaml-json, as a Haskell program: it links HsYAML, which is
// GPL-2.0-or-later, so it carries that license, and this package only talks to it over a pipe. It reads with the
// library's defaults: the core schema, duplicate keys and cycles refused. HsYAML's own test program, yaml-test,
// changes those: it allows duplicate keys and names keys its own way.
//
// One hsyaml-json process answers a whole corpus. The consensus image builds it from a pinned HsYAML release.
package hsyaml

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"

	"github.com/go-openapi/conformance-suites/yaml/consensus/internal/consensus"
	"github.com/go-openapi/conformance-suites/yaml/consensus/internal/jsonlines"
)

// ErrNotInstalled says the hsyaml-json program could not be found.
var ErrNotInstalled = errors.New("hsyaml: hsyaml-json is not installed; set HSYAML_JSON or put hsyaml-json on PATH")

// Answer is what hsyaml-json writes for one stream.
type Answer struct {
	Verdict   string   `json:"verdict"`
	RefusedBy string   `json:"refusedBy,omitempty"`
	Docs      int      `json:"docs,omitempty"`
	JSON      []string `json:"json,omitempty"`
	Message   string   `json:"message,omitempty"`
	Events    []string `json:"events,omitempty"`
	// RoundTrip is hsyaml-json's check of decode(encode(decode(document))) with HsYAML's encodeNode and decodeNode,
	// on an accepted stream.
	RoundTrip *consensus.RoundTrip `json:"roundTrip,omitempty"`
}

// Command is the hsyaml-json program: HSYAML_JSON when set, else hsyaml-json on PATH.
func Command() string {
	if set := os.Getenv("HSYAML_JSON"); set != "" {
		return set
	}
	found, err := exec.LookPath("hsyaml-json")
	if err != nil {
		return ""
	}

	return found
}

// Available reports whether hsyaml-json can be run.
func Available() bool { return Command() != "" }

// Version is the HsYAML release the program was built with, which the image writes beside it, or empty.
func Version() string {
	command := Command()
	if command == "" {
		return ""
	}
	out, err := os.ReadFile(command + ".version")
	if err != nil {
		return ""
	}

	return strings.TrimSpace(string(out))
}

// Reader is one hsyaml-json process that reads documents one after another.
type Reader struct {
	child jsonlines.Child
}

// New returns a reader that runs the hsyaml-json program at command. The process starts on the first document.
func New(command string) *Reader {
	return &Reader{child: jsonlines.Child{Argv: []string{command}}}
}

// Read returns hsyaml-json's answer for src.
//
// An exception HsYAML throws, as it does on invalid UTF-8, comes back as a refusal by the parser whose message starts
// "exception: ". When ctx ends first, or the process dies, Read returns an error and the next call starts a new
// process.
func (r *Reader) Read(ctx context.Context, src []byte) (Answer, error) {
	var a Answer
	if err := r.child.Ask(ctx, struct {
		Src []byte `json:"src"`
	}{src}, &a); err != nil {
		return Answer{}, err
	}

	return a, nil
}

// Close ends the process.
func (r *Reader) Close() { r.child.Close() }
