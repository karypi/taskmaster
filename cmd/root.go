// CLI entry point: executes the root command and initializes the application environment. It connects user input to business logic.

package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"taskmaster/internal/task"

	"github.com/spf13/cobra"
)

var (
	taskService *task.Service // Global variable holding the task service instance
	dataDir     string        // Global variable holding the data directory
)

var rootCmd = &cobra.Command{
	Use:   "task",                                        // Command name
	Short: "TaskMaster is a simple command-line task management tool",                  // Short description
	Long:  `TaskMaster makes it easy to manage your to-do items from the command line, supporting adding, viewing, completing, and deleting tasks.`, // Long description

	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Called before any subcommand (e.g., add, list, done, delete, stats) to initialize Storage and Service

		if dataDir == "" {
			home, err := os.UserHomeDir() // Get user home directory
			if err != nil {
				return fmt.Errorf("Failed to get user home directory: %w", err)
			}

			dataDir = filepath.Join(home, ".taskmaster") // Default data directory ~/.taskmaster
		}

		storage := task.NewStorage(dataDir)

		var err error
		taskService, err = task.NewService(storage)
		return err // If initialization fails, return the error
	},
}

func Execute() {
	// This function will be called to execute the root command.
	// You can add any initialization code here if needed.

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1) // Exit program with non-zero status code to indicate error
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&dataDir, "data-dir", "", "Data directory (default ~/.taskmaster)") // Add global flag
}
