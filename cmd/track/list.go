package track

import (
	"fmt"

	"github.com/alejandroibarra11/learn-tracker/internal/core"
	"github.com/alejandroibarra11/learn-tracker/internal/utils"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all sessions",
	Long:  `List all sessions by topic.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		tracker, err := core.NewTracker()
		if err != nil {
			return err
		}
		defer tracker.Close()
		sessions := tracker.GetAllSessions()
		for _, session := range sessions {
			expectedDisplay := "manual"
			if session.ExpectedDuration > 0 {
				expectedDisplay = utils.FormatDuration(session.ExpectedDuration)
			}
			fmt.Println(
				session.Topic,
				session.StartAt.Format("15:04:05"),
				session.EndAt.Format("15:04:05"),
				expectedDisplay,
				utils.FormatDuration(session.ActualDuration),
			)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
