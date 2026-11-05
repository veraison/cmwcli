// Copyright 2021-2026 Contributors to the Verasion project.
// SPDX-License-Identifier: Apache-2.0

package cmd

import _ "embed"

var (
	//go:embed testdata/cbor-in-1.cbor
	testCborIn1 []byte

	//go:embed testdata/cbor-in-2.cbor
	testCborIn2 []byte

	//go:embed testdata/cbor-in-3.cbor
	testCborIn3 []byte

	//go:embed testdata/collection-test.cbor
	testCollection []byte

	//go:embed testdata/expected-collection.cbor
	testExpectedCollection []byte

	//go:embed testdata/expected-record.cbor
	testExpectedRecord []byte

	//go:embed testdata/expected-amend-collection.cbor
	testExpectedAmendCollection []byte
)
