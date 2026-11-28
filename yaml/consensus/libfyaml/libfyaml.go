// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package libfyaml

import "github.com/go-openapi/conformance-suites/yaml/consensus/internal/parsers/libfyaml"

// Available reports whether python3 can import the libfyaml binding installed under [Home].
func Available() bool { return libfyaml.Available() }

// Home returns the directory hack/conformance/install-libfyaml.sh installs the binding into.
//
// It is LIBFYAML_HOME when set, and go-openapi/libfyaml under the user's cache directory otherwise.
// The install script reads the same variable.
func Home() string { return libfyaml.Home() }

// Load reads src under YAML 1.2 and returns the value of each document in it, written as JSON by json_dumps.
//
// When libfyaml fails, the error holds what the binding wrote: a parser message with a position,
// or a Python traceback. See the package documentation to tell them apart.
func Load(src []byte) ([]string, error) { return libfyaml.Load(src) }
