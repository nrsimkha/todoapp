/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"strings"
	"time"
	"todoapp/pkg/store"

	"github.com/spf13/cobra"
)

func NewAddCmd(ts store.Store) *cobra.Command {
	var dateStr string
	// addCmd represents the add command
	var addCmd = &cobra.Command{
		Use:   "add [description]",
		Short: "Add new task to your todo list. You can specify a due date with --due (format YYYY-MM-DD)",
		RunE: func(cmd *cobra.Command, args []string) error {
			var dueDate *time.Time
			if dateStr != "" {
				layout := "2006-01-02"
				t, err := time.Parse(layout, dateStr)
				if err != nil {
					return fmt.Errorf("invalid date format, expected YYYY-MM-DD: %w", err)
				}
				dueDate = &t
			}

			return add(strings.Join(args, " "), dueDate, ts)
		},
	}

	addCmd.Flags().StringVar(&dateStr, "due", "", "Due at (format YYYY-MM-DD)")

	return addCmd

}

func add(description string, dueDate *time.Time, ts store.Store) error {
	err := ts.AddTask(description, dueDate)
	if err != nil {
		return fmt.Errorf("adding task: %v", err)
	}
	return nil
}
