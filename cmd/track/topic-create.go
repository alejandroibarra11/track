package track

import (
	"github.com/alejandroibarra11/learn-tracker/internal/core"
	"github.com/alejandroibarra11/learn-tracker/internal/tui"
	"github.com/spf13/cobra"
)

var topicCreateCmd = &cobra.Command{
	Use:   "topic-create",
	Short: "Create a new topic interactively",
	Long:  `Create a new topic using an interactive TUI interface.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		tracker, err := core.NewTracker()
		if err != nil {
			return err
		}
		defer tracker.Close()

		err = tui.StartTopicCreator(tracker)
		if err != nil {
			return err
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(topicCreateCmd)
}
