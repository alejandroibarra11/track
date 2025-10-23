package track

import (
	"fmt"

	"github.com/alejandroibarra11/learn-tracker/internal/core"
	"github.com/alejandroibarra11/learn-tracker/internal/tui"
	"github.com/alejandroibarra11/learn-tracker/internal/utils"
	"github.com/spf13/cobra"
)

var startCmd = &cobra.Command{
	Use:   "start <topic>",
	Short: "Start a new session",
	Long:  `Start a new session by creating a new session and topic.`,
	Args:  cobra.RangeArgs(0, 2),
	RunE: func(cmd *cobra.Command, args []string) error {
		notes, err := cmd.Flags().GetString("notes")
		if err != nil {
			return err
		}
		tracker, err := core.NewTracker()
		if err != nil {
			return err
		}
		defer tracker.Close()
		if len(args) == 2 {
			expectedDuration, manual, err := utils.ParseExpectedDurationInput(args[1])
			if err != nil {
				return err
			}
			if err := tracker.StartSession(args[0], notes, expectedDuration); err != nil {
				return err
			}
			if manual {
				fmt.Printf("Manual session started for topic: %s (stop it with 'track stop')\n", args[0])
			} else {
				fmt.Println("Session started for topic:", args[0])
			}
			return nil
		}
		return StartSession(tracker)
	},
}

func StartSession(tracker *core.Tracker) error {
	topics, err := tracker.GetTopics()

	if err != nil {
		return err
	}
	choice, notes, expectedDuration, cancelled, err := tui.StartPicker(topics, "")
	if err != nil {
		return err
	}
	if cancelled && choice == "" {
		fmt.Println("Operación cancelada.")
		return nil
	}
	if err := tracker.StartSession(choice, notes, expectedDuration); err != nil {
		return err
	}
	if expectedDuration <= 0 {
		fmt.Printf("⏱️ Iniciada (manual): %s\n", choice)
	} else {
		fmt.Printf("⏱️ Iniciada: %s\n", choice)
	}

	// Show dashboard after starting session
	return StartDashboard()
}

func init() {
	startCmd.Flags().StringP("notes", "n", "", "Notas de la sesión")
	startCmd.Flags().StringP("expected-duration", "d", "", "Duración esperada de la sesión en minutos")
	rootCmd.AddCommand(startCmd)
}
