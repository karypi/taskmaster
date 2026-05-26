package cmd

import (
	"strconv"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var doneCmd = &cobra.Command{
	Use:   "done",
	Short: "Mark a task as completed",
	Args:  cobra.ExactArgs(1),
	Long:  `Use "task done 123" to mark task "123" as completed.`,
	Example: `  task done 123 # Mark task "123" as completed`,
	Run: func(cmd *cobra.Command, args []string) {
		id, err := strconv.Atoi(args[0])
		if err != nil {
			color.Red("Invalid task ID: %s", args[0])
			return
		}

		if err := taskService.Done(id); err != nil {
			color.Red("Failed to mark task %d as completed: %s", id, err.Error())
			return
		}
		color.Green("Task %d has been marked as completed.", id)
	},
}

func init() {
	rootCmd.AddCommand(doneCmd)
}