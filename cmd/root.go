/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"todoapp/pkg/store"

	"github.com/spf13/cobra"
)

func NewRootCmd(ts store.Store) *cobra.Command {
	// rootCmd represents the base command when called without any subcommands
	var rootCmd = &cobra.Command{
		Use:   "todoapp",
		Short: "A simple todo CLI app",
	}
	// attach subcommands, injecting the store
	rootCmd.AddCommand(NewAddCmd(ts))
	rootCmd.AddCommand(ListCmd(ts))
	rootCmd.AddCommand(AddDeleteCmd(ts))
	rootCmd.AddCommand(AddCompleteCmd(ts))
	rootCmd.AddCommand(AddClearCmd(ts))

	return rootCmd
}
