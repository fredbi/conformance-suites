// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Command corpus writes a YAML or JSON corpus, as gzipped JSON Lines.
//
// Usage:
//
//	corpus [-lang yaml|json] [-tier compact|extended|full] [-o FILE]
//
// The defaults are -lang yaml and -tier compact. Without -o, corpus writes to stdout.
// Every build is seeded and consults no parser or clock, so the release job and a reader who runs corpus write the
// same bytes. The extended tier takes about 24s for YAML and 8s for JSON.
//
// With -o, corpus writes to a temporary file beside FILE and renames it, so a failed build leaves no partial file.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	jsoncorpus "github.com/go-openapi/conformance-suites/json"
	"github.com/go-openapi/conformance-suites/yaml/yamlgen/yamlbuild"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "corpus:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("corpus", flag.ContinueOnError)
	lang := flags.String("lang", "yaml", "the grammar: yaml or json")
	tier := flags.String("tier", "compact", "the tier: compact, extended or full")
	out := flags.String("o", "", "the file to write, stdout when empty")

	if err := flags.Parse(args); err != nil {
		return err
	}

	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected arguments: %q", flags.Args())
	}

	write, err := builder(*lang, *tier)
	if err != nil {
		return err
	}

	if *out == "" {
		return write(stdout)
	}

	return writeFile(*out, write)
}

// builder returns the Write method of the named build.
func builder(lang, tier string) (func(io.Writer) error, error) {
	switch lang {
	case "yaml":
		switch tier {
		case "compact":
			return yamlbuild.Compact().Write, nil
		case "extended":
			return yamlbuild.Extended().Write, nil
		case "full":
			return yamlbuild.Full().Write, nil
		}
	case "json":
		switch tier {
		case "compact":
			return jsoncorpus.Compact().Write, nil
		case "extended":
			return jsoncorpus.Extended().Write, nil
		case "full":
			return jsoncorpus.Full().Write, nil
		}
	default:
		return nil, fmt.Errorf("-lang %q: want yaml or json", lang)
	}

	return nil, fmt.Errorf("-tier %q: want compact, extended or full", tier)
}

// writeFile writes to a temporary file in the target's directory and renames it over the target.
func writeFile(name string, write func(io.Writer) error) error {
	tmp, err := os.CreateTemp(filepath.Dir(name), filepath.Base(name)+".*")
	if err != nil {
		return err
	}

	if err := write(tmp); err != nil {
		return errors.Join(err, tmp.Close(), os.Remove(tmp.Name()))
	}

	if err := tmp.Close(); err != nil {
		return errors.Join(err, os.Remove(tmp.Name()))
	}

	return os.Rename(tmp.Name(), name)
}
