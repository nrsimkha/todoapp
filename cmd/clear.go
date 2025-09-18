/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"todoapp/pkg/store"

	"github.com/spf13/cobra"
)

func AddClearCmd(ts store.Store) *cobra.Command {
	// clearCmd represents the clear command
	var clearCmd = &cobra.Command{
		Use:   "clear",
		Short: "Clear all tasks from your todo list",
		Run: func(cmd *cobra.Command, args []string) {
			err := ts.Clear()
			if err != nil {
				fmt.Printf("Error clearing tasks: %v\n", err)
				return
			}
			fmt.Println("All tasks cleared.")
		},
	}
	return clearCmd
}
