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

func AddDeleteCmd(ts store.Store) *cobra.Command {
	return &cobra.Command{
		Use:   "delete",
		Short: "Delete a task from your todo list by ID",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			taskId, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("invalid task ID: %v", err)
			}
			return delete(taskId, ts)
		},
	}
}

func delete(id int, ts store.Store) error {
	ts.DeleteTask(id)
	return nil
}
