package track

import (
	"github.com/alejandroibarra11/learn-tracker/internal/core"
	"github.com/spf13/cobra"
)

var seedCmd = &cobra.Command{
	Use:   "seed",
	Short: "Seed the database with sample data",
	Long:  `Add sample data to the database for testing purposes.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		tracker, err := core.NewTracker()
		if err != nil {
			return err
		}
		defer tracker.Close()

		err = tracker.SeedDatabase()
		if err != nil {
			return err
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(seedCmd)
}
