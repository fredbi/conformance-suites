// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yamlv4

import (
	"testing"

	"github.com/go-openapi/conformance-suites/yaml/consensus/internal/consensus"
)

func TestStage(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want consensus.Stage
	}{
		{src: "a: [1\n", want: consensus.Parser},
		{src: "a: \"\\q\"\n", want: consensus.Parser},
		{src: "a: *nowhere\n", want: consensus.Composer},
		{src: "a: !!int x\n", want: consensus.Loader},
		{src: "? [1]\n: v\n", want: consensus.Loader},
	} {
		_, err := Load([]byte(tc.src))
		if err == nil {
			t.Errorf("%q: loaded", tc.src)

			continue
		}
		if got := Stage(err); got != tc.want {
			t.Errorf("%q: stage %s, want %s (%v)", tc.src, got, tc.want, err)
		}
	}
}
