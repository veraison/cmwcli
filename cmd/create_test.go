// Copyright 2026 Contributors to the Veraison project.
// SPDX-License-Identifier: Apache-2.0
package cmd

import (
	"bytes"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"io"
	"os"
	"testing"
)

func TestCreateRecord(t *testing.T) {
	outFilePath := "out.cbor"

	fs = afero.NewMemMapFs()
	err := afero.WriteFile(fs, "cbor-in-1.cbor", testCborIn1, 0644)
	assert.NoError(t, err)
	cmd := NewCreateCmd()

	args := []string{"--data=evidence:cbor-in-1.cbor", "--output=" + outFilePath}
	cmd.SetArgs(args)

	err = cmd.Execute()
	assert.NoError(t, err)

	actual, err := afero.ReadFile(fs, outFilePath)
	assert.NoError(t, err)
	expected := testExpectedRecord
	assert.NoError(t, err)

	assert.Equal(t, expected, actual, "Output record did not have expected contents")
}

func TestCreateCollection(t *testing.T) {
	outFilePath := "out.cbor"

	cmd := NewCreateCmd()
	fs = afero.NewMemMapFs()

	err := afero.WriteFile(fs, "cbor-in-1.cbor", testCborIn1, 0644)
	assert.NoError(t, err)

	err = afero.WriteFile(fs, "cbor-in-2.cbor", testCborIn2, 0644)
	assert.NoError(t, err)

	args := []string{"--data=cbor1:evidence:cbor-in-1.cbor", "--data=cbor2:evidence:cbor-in-2.cbor", "--output=" + outFilePath}
	cmd.SetArgs(args)

	err = cmd.Execute()
	assert.NoError(t, err)

	actual, err := afero.ReadFile(fs, outFilePath)
	assert.NoError(t, err)
	expected := testExpectedCollection
	assert.NoError(t, err)

	assert.Equal(t, expected, actual, "Output collection did not have expected contents")
}

// Output to stdout
func TestCreateRecord_Stdout(t *testing.T) {
	old := os.Stdout
	r, w, err := os.Pipe()
	assert.NoError(t, err)

	cmd := NewCreateCmd()

	err = afero.WriteFile(fs, "cbor-in-1.cbor", testCborIn1, 0644)
	assert.NoError(t, err)

	args := []string{"--data=evidence:cbor-in-1.cbor"}
	cmd.SetArgs(args)

	os.Stdout = w

	actualC := make(chan []byte)
	go func() {
		var buf bytes.Buffer
		io.Copy(&buf, r)
		actualC <- buf.Bytes()
	}()

	err = cmd.Execute()
	assert.NoError(t, err)

	w.Close()
	os.Stdout = old

	actual := <-actualC

	expected := testExpectedRecord

	assert.Equal(t, expected, actual, "Output record did not have expected contents")
}

func TestCreateCollection_Stdout(t *testing.T) {
	old := os.Stdout
	r, w, err := os.Pipe()
	assert.NoError(t, err)

	cmd := NewCreateCmd()

	err = afero.WriteFile(fs, "cbor-in-1.cbor", testCborIn1, 0644)
	assert.NoError(t, err)

	err = afero.WriteFile(fs, "cbor-in-2.cbor", testCborIn2, 0644)
	assert.NoError(t, err)

	args := []string{"--data=cbor1:evidence:cbor-in-1.cbor", "--data=cbor2:evidence:cbor-in-2.cbor"}
	cmd.SetArgs(args)

	os.Stdout = w

	actualC := make(chan []byte)
	go func() {
		var buf bytes.Buffer
		_, err := io.Copy(&buf, r)
		assert.NoError(t, err)
		actualC <- buf.Bytes()
	}()

	err = cmd.Execute()
	assert.NoError(t, err)

	w.Close()
	os.Stdout = old
	actual := <-actualC

	expected := testExpectedCollection

	assert.Equal(t, expected, actual, "Output collection did not have expected contents")
}

func TestAmendFromRecord(t *testing.T) {
	//TODO
}
func TestAmendFromCollection(t *testing.T) {
	outFilePath := "out.cbor"

	fs = afero.NewMemMapFs()
	err := afero.WriteFile(fs, "collection.cbor", testCollection, 0644)
	err = afero.WriteFile(fs, "cbor-in-3.cbor", testCborIn3, 0644)
	assert.NoError(t, err)
	cmd := NewAmendCmd()

	args := []string{"--cmw=collection.cbor", "--evidence=cbor-in-3.cbor", "--label=cbor3", "--output="+ outFilePath}
	cmd.SetArgs(args)

	err := cmd.Execute()
	assert.NoError(t, err)

	actual, err := afero.ReadFile(outFilePath)
	assert.NoError(t, err)
	expected, err := testExpectedAmendCollection
	assert.NoError(t, err)

	assert.Equal(t, expected, actual, "Output CMW did not have expected contents")
}
