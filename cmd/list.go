/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"
	"todoapp/pkg/store"

	"text/tabwriter"

	"github.com/spf13/cobra"
)

// listCmd represents the list command
func ListCmd(ts store.Store) *cobra.Command {

	return &cobra.Command{Use: "list",
		Short: "List all tasks in your todo list",
		RunE: func(cmd *cobra.Command, args []string) error {
			return list(ts)
		},
	}
}

func list(ts store.Store) error {
	// This function will list all tasks
	// You can access the task store here if needed
	tasks, err := ts.ListTasks()
	if err != nil {
		return fmt.Errorf("listing tasks: %v", err)
	}
	if len(tasks) == 0 {
		fmt.Println("No tasks found.")
		return nil
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 2, 4, ' ', 0)
	w.Write([]byte("ID\tDescription\tCompleted\tDueDate\tCreatedAt\t\n"))
	for _, task := range tasks {
		w.Write([]byte(fmt.Sprintf("%d\t%s\t%t\t%s\t%s\t\n", task.ID, task.Description, task.Completed, task.DueDate, task.CreatedAt.Format("2006-01-02 15:04:05"))))
	}
	w.Flush()
	return nil
}
