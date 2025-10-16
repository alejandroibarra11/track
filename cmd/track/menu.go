package track

import (
	"github.com/alejandroibarra11/learn-tracker/internal/core"
	"github.com/alejandroibarra11/learn-tracker/internal/tui"
	"github.com/spf13/cobra"
)

var menuCmd = &cobra.Command{
	Use:   "menu",
	Short: "Show the menu",
	Long:  `Show the menu.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return StartMenu()
	},
}

func init() {
	rootCmd.AddCommand(menuCmd)
}

func StartMenu() error {
	tracker, err := core.NewTracker()
	if err != nil {
		return err
	}
	defer tracker.Close()
	return tui.StartMenu(tracker)
}
