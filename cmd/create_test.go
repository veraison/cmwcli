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
		_, err := io.Copy(&buf, r)
		assert.NoError(t, err)
		actualC <- buf.Bytes()
	}()

	err = cmd.Execute()
	assert.NoError(t, err)

	err = w.Close()
	assert.NoError(t, err)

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

	err = w.Close()
	assert.NoError(t, err)

	os.Stdout = old
	actual := <-actualC

	expected := testExpectedCollection

	assert.Equal(t, expected, actual, "Output collection did not have expected contents")
}

func TestCreate_Invalid_Filename(t *testing.T) {
	cmd := NewCreateCmd()
	cmd.SilenceErrors = true
	cmd.SilenceUsage = true

	args := []string{"--data=evidence:../testdata/invalidFilename.cbor"}
	cmd.SetArgs(args)

	err := cmd.Execute()
	assert.EqualError(t, err, "error accessing cbor data (../testdata/invalidFilename.cbor) in file: open /../testdata/invalidFilename.cbor: file does not exist")
}

func TestCreate_Empty_File(t *testing.T) {
	cmd := NewCreateCmd()
	cmd.SilenceErrors = true
	cmd.SilenceUsage = true

	err := afero.WriteFile(fs, "empty.cbor", []byte{}, 0644)
	assert.NoError(t, err)

	args := []string{"--data=evidence:empty.cbor"}
	cmd.SetArgs(args)

	err = cmd.Execute()
	assert.EqualError(t, err, "error converting file (empty.cbor) into CMW record: empty value")
}

func TestCreate_No_Files(t *testing.T) {
	cmd := NewCreateCmd()
	cmd.SilenceErrors = true
	cmd.SilenceUsage = true

	args := []string{}
	cmd.SetArgs(args)

	err := cmd.Execute()
	assert.EqualError(t, err, "no data inputted")
}

func TestCreateCollection_Invalid_Cmwc_t(t *testing.T) {
	cmd := NewCreateCmd()
	cmd.SilenceErrors = true
	cmd.SilenceUsage = true

	err := afero.WriteFile(fs, "cbor-in-1.cbor", testCborIn1, 0644)
	assert.NoError(t, err)

	err = afero.WriteFile(fs, "cbor-in-2.cbor", testCborIn2, 0644)
	assert.NoError(t, err)

	args := []string{"--data=cbor1:evidence:cbor-in-1.cbor", "--data=cbor2:evidence:cbor-in-2.cbor", "--cmwc_t=INVALID"}
	cmd.SetArgs(args)

	err = cmd.Execute()
	assert.EqualError(t, err, "error creating collection: invalid collection type: \"INVALID\".  URI is not absolute")
}
