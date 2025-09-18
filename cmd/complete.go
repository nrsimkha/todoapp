/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"strconv"
	"todoapp/pkg/store"

	"github.com/spf13/cobra"
)

func AddCompleteCmd(ts store.Store) *cobra.Command {
	return &cobra.Command{
		Use:   "complete",
		Short: "Mark a task as completed in your todo list",
		RunE: func(cmd *cobra.Command, args []string) error {
			taskId, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("invalid task ID: %v", err)
			}
			return complete(taskId, ts)
		},
	}
}

func complete(id int, ts store.Store) error {
	ts.MarkComplete(id)
	return nil
}
