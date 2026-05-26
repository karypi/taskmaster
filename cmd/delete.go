package cmd

import (
	"fmt"
	"strconv"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:     "delete [ID]",
	Short:   "Delete a task",
	Aliases: []string{"del", "rm"},   // Aliases: the command supports three equivalent invocations: task del 1, task rm 2, task delete 345
	Example: ` task delete 1`,
	Run: func(cmd *cobra.Command, args []string) {

		// Parse the task ID: convert string to integer
		id, err := strconv.Atoi(args[0])
		if err != nil {
			color.Red("Invalid task ID: %s", args[0])
			return
		}

		// Confirmation prompt
		fmt.Printf("Confirm deletion of task %d? (y/n): ", id)
		var confirm string
		fmt.Scanln(&confirm)
		if confirm != "y" && confirm != "Y" {
			color.Yellow("Deletion operation cancelled.")
			return
		}

		// Delete the task
		if err := taskService.Delete(id); err != nil {
			color.Red("Failed to delete task: %s", err.Error())
			return
		}

		color.Green("Task %d has been deleted successfully.", id)
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}
