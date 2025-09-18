/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package main

import (
	"log"
	"os"
	"todoapp/cmd"

	//"todoapp/pkg/store/csv"
	sqliteStore "todoapp/pkg/store/sqlite"
)

func main() {

	// initialize your database connection
	s, err := sqliteStore.New()
	if err != nil {
		log.Fatalf("failed to create sqlite store: %v", err)
	}
	err = s.CreateTable()
	if err != nil {
		log.Fatalf("failed to create tasks table: %v", err)
	}
	defer s.Close()
	// use dependency injection to pass the store to your commands
	// create the store once
	/* 	taskStore, err := csv.New("tasks.csv")
	   	if err != nil {
	   		log.Fatalf("failed to create csv task store: %v", err)
	   	} */
	// pass it into your root command
	rootCmd := cmd.NewRootCmd(s)

	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
		os.Exit(1)
	}
	//cmd.Execute()
}
