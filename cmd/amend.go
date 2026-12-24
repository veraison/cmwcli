package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"github.com/veraison/cmw"
	"os" // Going to need to migrate this to afero
)

// amendCmd represents the amend command
var amendCmd = NewAmendCmd()

func NewAmendCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "amend",
		Short: "Amend CBOR Evidence file(s) to a CBOR CMW file",
		Long: `Amend CBOR Evidence file(s) to a CBOR CMW file
	For Example:

	cmwcli amend --cmw cmw.cbor --evidence evidence.cbor --label "evidence" [--evidence evidence2.cbor --label "evidence2"] [--output out.cbor]`,
		Run: func(cmd *cobra.Command, args []string) {
			// Read flags
			cmwLocation, err := cmd.Flags().GetString("cmw")
			if cmwLocation == "" || err != nil {
				fmt.Println("No cmw found")
				return
			}

			evidence, err := cmd.Flags().GetStringSlice("evidence")
			if len(evidence) == 0 || err != nil {
				fmt.Println("No evidence found")
				return
			}

			label, err := cmd.Flags().GetStringSlice("label")
			if len(label) == 0 || err != nil {
				fmt.Println("No evidence labels found")
				return
			}
			if len(evidence) != len(label) {
				fmt.Println("Failed to amend to cmw - Non-equal amount of evidence files and labels input.")
				fmt.Println("Given", len(evidence), "files, but", len(label), "labels.")
				fmt.Println("Each file must have its own label.")
				return
			}

			outputLocation, err := cmd.Flags().GetString("output")
			if err != nil {
				fmt.Println("Error getting output file name")
				fmt.Println(err)
				return
			}
			if outputLocation == "" {
				outputLocation = cmwLocation
			}

			// Open CMW File
			cmwFile, err := os.ReadFile(cmwLocation)
			if err != nil {
				fmt.Println("Error opening CMW file")
				fmt.Println(err)
				return
			}

			var cmwInput cmw.CMW
			err = cmwInput.UnmarshalCBOR(cmwFile)
			if err != nil {
				fmt.Println("Error unmarshalling CMW file from CBOR")
				fmt.Println(err)
				return
			}

			// If a CMW record, convert to a Collection
			if cmwInput.GetKind() == cmw.KindMonad {
				monadValue, err := cmwInput.GetMonadValue()
				if err != nil {
					fmt.Println("Error: Malformed CMW input")
					fmt.Println(err)
					return
				}
				monadType, err := cmwInput.GetMonadType()

				monadIndicators, err := cmwInput.GetMonadIndicator()

				monadAsCmw, err := cmw.NewMonad(monadType, monadValue, monadIndicators)
				cmwInputRef, err := cmw.NewCollection("https://example.com") // TODO: Replace temp
				cmwInput = *cmwInputRef
				cmwInput.AddCollectionItem("foo", monadAsCmw) // What should the label of the first record be?
			}

			// Iterate over evidence files
			for i, e := range evidence {
				evidenceData, err := os.ReadFile(e)
				if err != nil {
					fmt.Println("Error accessing cbor data in file", e)
					fmt.Println(err)
					return
				}
				// Add evidence as records in collection
				newCMWItem, err := cmw.NewMonad("application/eat+cbor", evidenceData, 4)
				err = cmwInput.AddCollectionItem(label[i], newCMWItem)
				if err != nil {
					fmt.Println("Error adding evidence from file", e, "to CMW collection")
					fmt.Println(err)
					return
				}
			}
			// Write CMW to output file
			cmwOutput, err := cmwInput.MarshalCBOR()
			if err != nil {
				fmt.Println("Error marshalling CMW to CBOR")
				fmt.Println(err)
				return
			}

			err = os.WriteFile(outputLocation, cmwOutput, 0666)
			if err != nil {
				fmt.Println("Error writing CMW to CBOR file")
				fmt.Print(err)
				return
			}
		},
	}

	cmd.Flags().StringP("cmw", "c", "", "Location of CMW file")
	cmd.Flags().StringP("evidence", "e", "", "Location of CBOR evidence")
	cmd.Flags().StringSliceP("label", "l", nil, "Label for CBOR evidence")
	cmd.Flags().StringP("output", "o", "", "Location of output file")
	return cmd
}
