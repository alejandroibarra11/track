package track

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "track",
	Short: "Track your learning progress",
	Long:  `Track your learning progress by creating sessions and topics.`,
}

func Execute() error {
	if err := rootCmd.Execute(); err != nil {
		return err
	}
	return nil
}
