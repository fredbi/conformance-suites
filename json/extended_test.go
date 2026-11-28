// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package jsoncorpus_test

import (
	"bytes"
	"testing"

	jsoncorpus "github.com/go-openapi/conformance-suites/json"
	"github.com/go-openapi/conformance-suites/suite"
)

// extendedCeiling caps the size of the extended tier, which each release attaches.
// The tier measured 760KB on 2026-11-28.
const extendedCeiling = 1 << 20

// TestTheExtendedTierIsTheSameBytesTwice builds the extended tier twice and compares the bytes.
//
// No stored copy of the extended tier exists to diff against, so this test and the size ceiling
// catch a generator change that makes a release's asset differ from a reader's rebuild, or blows it up.
func TestTheExtendedTierIsTheSameBytesTwice(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the extended tier twice, about 16s")
	}

	var first, second bytes.Buffer
	if err := jsoncorpus.Extended().Write(&first); err != nil {
		t.Fatal(err)
	}

	if err := jsoncorpus.Extended().Write(&second); err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(first.Bytes(), second.Bytes()) {
		t.Fatal("two builds of the extended tier differ")
	}

	if first.Len() > extendedCeiling {
		t.Errorf("the extended tier is %d bytes, over the %d ceiling", first.Len(), extendedCeiling)
	}

	header, cases, err := suite.ReadAll(bytes.NewReader(first.Bytes()))
	if err != nil {
		t.Fatal(err)
	}

	if header.Tier != "extended" {
		t.Errorf("tier %q", header.Tier)
	}

	t.Logf("extended tier: %d cases, %d bytes", len(cases), first.Len())
}
