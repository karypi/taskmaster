package cmd

import (
	"fmt"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Display task statistics",
	Run: func(cmd *cobra.Command, args []string) {
		total, completed, pending := taskService.Stats() // Get task statistics
		color.Cyan("Task Statistics:")
		fmt.Printf("  Total: %d\n", total)
		fmt.Printf("  Completed: %s\n", color.GreenString("%d", completed))
		fmt.Printf("  Pending: %s\n", color.YellowString("%d", pending))

		if total > 0 {
			rate := float64(completed) / float64(total) * 100
			fmt.Printf("  Completion Rate: %.2f%%\n", rate)
		}
	},
}

func init() {
	rootCmd.AddCommand(statsCmd)
}
