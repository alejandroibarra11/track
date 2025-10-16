package track

import (
	"fmt"

	"github.com/alejandroibarra11/learn-tracker/internal/core"
	"github.com/spf13/cobra"
)

var topicAddCmd = &cobra.Command{
	Use:   "topic-add",
	Short: "Add a new topic",
	Long:  `Add a new topic.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		skill, err := cmd.Flags().GetString("skill")
		if err != nil {
			return err
		}
		tracker, err := core.NewTracker()
		if err != nil {
			return err
		}
		defer tracker.Close()
		tracker.AddTopic(args[0], skill)
		fmt.Println("Topic added:", args[0])
		return nil
	},
}

func init() {
	rootCmd.AddCommand(topicAddCmd)
	topicAddCmd.Flags().String("skill", "", "Skill of the topic")
}
