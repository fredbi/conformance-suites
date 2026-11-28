// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package goyaml

import "github.com/go-openapi/conformance-suites/yaml/consensus/internal/parsers/yamlv3"

// Load decodes each document in src into any with yaml.NewDecoder, and returns the values in order.
//
// The values keep yaml.v3's types, where JSON would lose them: "1.0: a" gives a map with the float64 key 1,
// "1: a" one with the int key 1, and "~: a" one with the nil key.
// The error starts with "yaml.v3: " and wraps yaml.v3's own.
func Load(src []byte) ([]any, error) { return yamlv3.Load(src) }

// LoadJSON is [Load], with each document's value written as JSON, to compare with libfyaml.Load.
//
// It returns [ErrNotJSON] when yaml.v3 reads the document and JSON cannot write the value:
// a float or nil key, as in "1.0: a" or "~: a", a NaN or an infinity.
// An int key is written as a string, so "1: a" gives {"1":"a"}.
func LoadJSON(src []byte) ([]string, error) { return yamlv3.LoadJSON(src) }

// ErrNotJSON is the error [LoadJSON] returns when JSON cannot write a value yaml.v3 read.
var ErrNotJSON = yamlv3.ErrNotJSON
