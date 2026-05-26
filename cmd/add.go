// Add task command

/*
Other subcommands (list/done/delete/stats) follow a similar structure:
	1. Define parameter variables
	2. Create a cobra.Command
	3. Handle logic in Run
	4. Register the command in init
*/

// add.go - implementation of the 'add' subcommand
// This file implements the TaskMaster 'add' subcommand to add a new task to the list

package cmd

import (
	"fmt"
	"strings"
	"taskmaster/internal/task" // import internal task management package

	"github.com/fatih/color" // used for colored console output
	"github.com/spf13/cobra" // Cobra CLI framework
)

// Command-line parameter variables
var (
	addPriority string   // Priority specified when adding a task (low/medium/high)
	addTags     []string // Tags specified when adding a task
)

// addCmd defines the 'add' subcommand
var addCmd = &cobra.Command{
	Use:     "add [task title]",                                                        // Usage: task add <task title>
	Short:   "Add a new task",                                                        // Short description
	Long:    `Use "task add [task title] --priority=high --tags=work,urgent" to add a new task.`, // Detailed help information
	Args:    cobra.ExactArgs(1),                                                        // Argument validation: require exactly 1 positional argument
	Example: `  task add "Learning Go Development" --priority=high --tags=study`,       // Example usage

	// Run: core logic for the command; prevents empty or whitespace-only titles
	Run: func(cmd *cobra.Command, args []string) {
		// 1. Retrieve and trim the task title argument
		title := strings.TrimSpace(args[0]) // Get the first positional argument (task title)
		if title == "" {
			color.Red("Error: Task description cannot be empty") // Red output error message
			return
		}

		// 2. Validate the priority parameter
		priority := task.Priority(addPriority)
		if !isValidPriority(priority) {
			color.Red("Error: Invalid priority '%s', must be low, medium, or high", addPriority)
			return
		}

		// 3. Call the service layer's Add method to create the task
		// taskService is a global service instance initialized in root.go's PersistentPreRunE
		t := taskService.Add(title, priority, addTags)

		// 4. Print success message (green)
		color.Green("Task added successfully! ID: %d, Title: %s, Priority: %s", t.ID, t.Title, t.Priority)
		if len(t.Tags) > 0 {
			fmt.Printf("Tags: %s\n", strings.Join(t.Tags, ", "))
		}
	},
}

// init: called automatically at package initialization to register subcommands and flags
func init() {
	rootCmd.AddCommand(addCmd) // Register addCmd under rootCmd

	// Add priority flag: --priority or -p, default is medium
	addCmd.Flags().StringVarP(&addPriority, "priority", "p", "medium", "Task priority (low/medium/high)")
	// Add tags flag: --tags or -t; supports comma-separated tags
	addCmd.Flags().StringSliceVarP(&addTags, "tags", "t", []string{}, "Task tags (comma-separated)")
}

// isValidPriority validates whether the priority value is valid
// Parameters:
//
//	p: priority value of type task.Priority
//
// Returns:
//
//	bool: returns true if the priority is valid, otherwise false
func isValidPriority(p task.Priority) bool {
	return p == task.PriorityLow || p == task.PriorityMedium || p == task.PriorityHigh
}
