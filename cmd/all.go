/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// allCmd represents the all command
var allCmd = &cobra.Command{
	Use:   "all",
	Short: "Show all system metrics",
	Long: `Show all system metrics including CPU, memory, and disk usage.

This command combines output from CPU, memory, and disk commands to provide
a comprehensive view of system resource usage. It's intended to be used by
the srmon service for complete system monitoring.

Example:
  srmon all
`,
	Run: func(cmd *cobra.Command, args []string) {
		//============= CPU Usage =============//
		fmt.Println("=== CPU Usage ===")
		cpuCmd.Run(cmd, args)

		//============= Memory Usage =============//
		fmt.Println("\n=== Memory Usage ===")
		memCmd.Run(cmd, args)

		//============= Disk Usage =============//
		fmt.Println("\n=== Disk Usage ===")
		diskCmd.Run(cmd, args)
	},
}

func init() {
	rootCmd.AddCommand(allCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// allCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// allCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
