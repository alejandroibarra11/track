package track

import (
	"fmt"

	"github.com/alejandroibarra11/learn-tracker/internal/core"
	"github.com/spf13/cobra"
)

var stopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop the last session",
	Long:  `Stop the last session.`,

	RunE: func(cmd *cobra.Command, args []string) error {
		tracker, err := core.NewTracker()
		if err != nil {
			return err
		}
		defer tracker.Close()
		tracker.StopLastSession()
		fmt.Println("Session stopped")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(stopCmd)
}
