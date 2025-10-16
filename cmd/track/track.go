package track

import (
	"fmt"

	"github.com/alejandroibarra11/learn-tracker/internal/core"
	"github.com/alejandroibarra11/learn-tracker/internal/tui"
	"github.com/spf13/cobra"
)

var trackCmd = &cobra.Command{
	Use:   "track",
	Short: "Track your learning progress",
	Long:  `Track your learning progress by creating sessions and topics.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return StartDashboard()
	},
}

func init() {
	rootCmd.AddCommand(trackCmd)
}

func StartDashboard() error {
	tracker, err := core.NewTracker()
	if err != nil {
		return err
	}
	defer tracker.Close()
	activeSession, err := tracker.GetActiveSession()
	if err != nil {
		return err
	}
	// if activeSession == nil {
	// 	return StartSession(tracker)
	// }
	if err != nil {
		fmt.Println("Error notifying:", err)
	}
	_, _, createSession, cancelled, err := tui.StartDashboard(tracker, activeSession)
	if createSession {
		return StartSession(tracker)
	}
	if err != nil {
		return err
	}
	if cancelled {
		fmt.Println("Operación cancelada.")
		return nil
	}

	return nil
}
