// Copyright 2026 Contributors to the Veraison project.
// SPDX-License-Identifier: Apache-2.0
package cmd

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/afero"
	"github.com/spf13/cobra"
	"github.com/veraison/cmw"
)

var (
	cmwCreateData       []string
	cmwCreateOutputFile string
	cmwCreateCmwc_t     string
)

type data struct {
	label     string
	indicator cmw.Indicator
	filePath  string
}

// create contains the logic of the Create Command
func create(cmd *cobra.Command, args []string) error {
	data, err := parseCmwCreateArgs()
	if err != nil {
		return err
	}

	// Convert all files into records
	recordRefs := []*cmw.CMW{}
	for _, d := range data {
		file, err := afero.ReadFile(fs, d.filePath)
		if err != nil {
			return fmt.Errorf("error accessing cbor data (%s) in file: %s", d.filePath, err)
		}
		newRecordRef, err := cmw.NewMonad("application/eat+cbor", file, d.indicator)
		if err != nil {
			return fmt.Errorf("error converting file (%s) into CMW record: %s", d.filePath, err)
		}
		recordRefs = append(recordRefs, newRecordRef)
	}

	// If > 1 record created, add all records to a collection
	var cmwOutput *cmw.CMW
	if len(recordRefs) == 1 {
		// Create record
		cmwOutput = recordRefs[0]
	} else {
		// Create collection
		cmwOutput, err = cmw.NewCollection(cmwCreateCmwc_t)
		if err != nil {
			return fmt.Errorf("error creating collection: %s", err)
		}

		// Add all records to collection
		for i, record := range recordRefs {
			err = cmwOutput.AddCollectionItem(data[i].label, record)
			if err != nil {
				return fmt.Errorf("error adding evidence from file (%s) to CMW collection: %s", data[i].filePath, err)
			}
		}
	}

	cmwBytes, err := cmwOutput.MarshalCBOR()
	if err != nil {
		return errors.New("error marshalling CMW to a CBOR file. Maybe check the input file is valid CBOR?")
	}

	if cmwCreateOutputFile == "" {
		// Write to output file
		fmt.Printf("%s", cmwBytes)
	} else {
		// Write to file
		err = afero.WriteFile(fs, cmwCreateOutputFile, cmwBytes, 0644)
		if err != nil {
			return errors.New("error writing to file")
		}
	}
	return nil
}

// NewCreateCmd builds the create command
func NewCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a Conceptual Message Wrapper from (CBOR only) evidence file(s), with appropriate labels",
		Long: `create a Conceptual Message Wrapper from (CBOR only) evidence file(s)

	To create a CMW record, enter a CBOR evidence file, and prepend it with the identifier 'evidence'.

		For example:
		cmwcli create --data evidence:evidence.cbor

	To create a CMW collection, enter multiple CBOR evidence files, and prepend each with a label, and the identifier 'evidence'.
	The --cmwc_t flag can be optionally added to include a __cmwc_t on the resultant collection.

		For example:
		cmwcli create --data label1:evidence:evidence1.cbor --data label2:evidence:evidence2.cbor --cmwc_t "https://example.com"

	To save the generated CMW to a file, include the --output flag. Else, the CMW is directed to stdout.

		For example:
		cmwcli create --data evidence:evidence.cbor --output out.cbor`,
		RunE: create,
	}
	cmd.Flags().StringArrayVarP(&cmwCreateData, "data", "d", []string{}, `Input Data, in form label:indicator:file (or indicator:file for a record).
	An indicator can only take the value evidence (short: ev).`)
	cmd.Flags().StringVarP(&cmwCreateOutputFile, "output", "o", "", "Location of output file")
	cmd.Flags().StringVarP(&cmwCreateCmwc_t, "cmwc_t", "c", "", "The __cmwc_t of the parent collection")
	return cmd

}

func parseCmwCreateArgs() ([]data, error) {
	if len(cmwCreateData) == 0 {
		return nil, fmt.Errorf("no data inputted")
	}

	createDataStruct := make([]data, len(cmwCreateData))

	// Case: Creating Record
	if len(cmwCreateData) == 1 {
		createDataRaw := strings.SplitN(cmwCreateData[0], ":", 2)

		if len(createDataRaw) != 2 {
			return nil, fmt.Errorf("attempted to create record with improper --data argument. Expected indicator:filePath, instead recieved %d terms: %s", len(createDataRaw), createDataRaw)
		}

		indicator, err := selectIndicator(createDataRaw[0])
		if err != nil {
			return nil, fmt.Errorf("attempted to parse indicator for record: %s. %s.", createDataRaw, err)
		}

		createDataStruct[0] = data{
			label:     "",
			indicator: indicator,
			filePath:  createDataRaw[1],
		}
		// Case: Creating Collection
	} else {
		for i, v := range cmwCreateData {
			createDataRaw := strings.SplitN(v, ":", 3)

			if len(createDataRaw) != 3 {
				return nil, fmt.Errorf("attempted to create collection with improper --data argument. Expected label:indicator:filePath, instead recieved %d terms: %s", len(createDataRaw), createDataRaw)
			}

			indicator, err := selectIndicator(createDataRaw[1])
			if err != nil {
				return nil, fmt.Errorf("attempted to parse indicator for record: %s. %s.", createDataRaw, err)
			}

			createDataStruct[i] = data{
				label:     createDataRaw[0],
				indicator: indicator,
				filePath:  createDataRaw[2],
			}
		}
	}

	return createDataStruct, nil
}

func selectIndicator(indString string) (cmw.Indicator, error) {
	var ind cmw.Indicator
	switch indString {
	case "evidence", "ev":
		ind.Set(cmw.Evidence)
	default:
		return ind, fmt.Errorf(`received unsupported indicator %q;  only "evidence" is currently supported`, indString)
	}
	return ind, nil
}
func init() {
	rootCmd.AddCommand(NewCreateCmd())
}
