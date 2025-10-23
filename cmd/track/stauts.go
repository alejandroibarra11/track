package track

import (
	"fmt"
	"time"

	"github.com/alejandroibarra11/learn-tracker/internal/core"
	"github.com/alejandroibarra11/learn-tracker/internal/utils"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Get the status of the last session",
	Long:  `Get the status of the last session.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		tracker, err := core.NewTracker()
		if err != nil {
			return err
		}
		defer tracker.Close()
		session, err := tracker.GetActiveSession()
		if err != nil {
			if err.Error() == "sql: no rows in result set" {
				fmt.Println("No active session found")
				return nil
			}
			return err
		}
		if session == nil {
			fmt.Println("No active session found")
			return nil
		}
		currentDuration := time.Since(session.StartAt)
		if session.ExpectedDuration <= 0 {
			fmt.Printf(
				"Active session: %s (started at %s, expected duration: manual, current duration: %s)\n",
				session.Topic,
				session.StartAt.Format("15:04:05"),
				utils.FormatDuration(currentDuration),
			)
			fmt.Println("This session will keep running until you stop it with 'track stop'.")
			return nil
		}
		fmt.Printf(
			"Active session: %s (started at %s, expected duration: %s, current duration: %s)\n",
			session.Topic,
			session.StartAt.Format("15:04:05"),
			utils.FormatDuration(session.ExpectedDuration),
			utils.FormatDuration(currentDuration),
		)
		if currentDuration > session.ExpectedDuration {
			fmt.Println("Session has exceeded the expected duration")
		} else {
			fmt.Printf("Session is within the expected duration (remaining: %s)\n", utils.FormatDuration(session.ExpectedDuration-currentDuration))
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
}
