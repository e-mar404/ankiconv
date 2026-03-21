package cmd

import (
	"fmt"
	"os"

	"github.com/e-mar404/ankiconv/anki"
	"github.com/spf13/cobra"
)

var (
	output  string
	file    string
	rootCmd = cobra.Command{
		Use:   "ankiconv",
		Short: "convert markdown file to anki import files",
		RunE: func(cmd *cobra.Command, args []string) error {
			// check if file is a markdown file

			f, err := os.Open(file)
			if err != nil {
				return err
			}

			outBytes, err := anki.Conv(f)
			if err != nil {
				return err
			}

			fmt.Printf("successfully converted md file to bytes:\n %s\n", outBytes)

			return nil
		},
	}
)

func init() {
	rootCmd.Flags().StringVarP(&file, "file", "f", "", "md file to convert")
	rootCmd.Flags().StringVarP(&output, "output", "o", "ankiconv.txt", "anki file to use for import")

	rootCmd.MarkFlagRequired("file")
}

func Execute() {
	rootCmd.Execute()
}
