package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
)

var (
	listTag     string // Filter tasks by tag
	listShowAll bool   // Whether to show all tasks (including completed ones)
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all tasks, optionally filtered by tag and showing all tasks",
	Long:  `Use "task list --tag=work --all" to list all tasks with tag "work".`,
	Example: `  task list # View all incomplete tasks
	  task list --all # View all tasks (including completed ones)
	  task list -t study # View all tasks with the "study" tag, filtered by tag`,
	Run: func(cmd *cobra.Command, args []string) {
		tasks := taskService.List(listTag, listShowAll) // Get task list; supports tag filtering and showing all tasks
		if len(tasks) == 0 {
			color.Yellow("no tasks found.")
			return
		}

		// Use tablewriter to format the task list output
		table := tablewriter.NewWriter(os.Stdout)
		table.SetHeader([]string{"ID", "Status", "Priority", "Task", "Tags", "Created At"})
		table.SetBorder(false)       // Remove table border
		table.SetAutoWrapText(false) // Do not auto-wrap text

		// Iterate over the task list and add rows based on status and priority
		for _, t := range tasks {
			status := "Incomplete"
			statusColor := color.YellowString
			if t.Done {
				status = "Completed"
				statusColor = color.GreenString
			}

			// Apply color based on priority
			priorityColor := color.WhiteString
			switch t.Priority {
			case "high":
				priorityColor = color.RedString
			case "medium":
				priorityColor = color.YellowString
			case "low":
				priorityColor = color.GreenString
			}

			// Tags display: show "-" if no tags, otherwise show comma-separated tags list
			tags := "-"
			if len(t.Tags) > 0 {
				tags = strings.Join(t.Tags, ", ")
			}

			// Append to the table
			table.Append([]string{
				fmt.Sprintf("%d", t.ID),
				statusColor(status),
				priorityColor(string(t.Priority)),
				t.Title,
				tags,
				t.CreatedAt.Format("01-02 15:04"),
			})
		}

		table.Render()
		fmt.Printf("Total %d tasks.\n", len(tasks))
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
	listCmd.Flags().StringVarP(&listTag, "tag", "t", "", "Filter tasks by tag")
	listCmd.Flags().BoolVarP(&listShowAll, "all", "a", false, "Show all tasks")
}
