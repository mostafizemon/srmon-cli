/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/shirou/gopsutil/v3/mem"
	"github.com/spf13/cobra"
)

// memCmd represents the mem command
var memCmd = &cobra.Command{
	Use:   "mem",
	Short: "Show memory usage",
	Long: `Show memory usage for the host machine.

This command retrieves current memory statistics including total, available,
used, and virtual memory. It's intended to be used by the srmon service
for lightweight monitoring and quick checks.

Example:
  srmon mem
`,
	Run: func(cmd *cobra.Command, args []string) {
		per,err := mem.VirtualMemory()

		if err != nil {
			fmt.Printf("error getting memory percent: %v\n", err)
			return
		}
		fmt.Printf("Total: %.2f GB, \nAvailable: %.2f GB, \nUsed: %.2f GB, \nUsedPercent: %.2f%%\n", float64(per.Total)/1024/1024/1024, float64(per.Available)/1024/1024/1024, float64(per.Used)/1024/1024/1024, per.UsedPercent)
	},
}

func init() {
	rootCmd.AddCommand(memCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// memCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// memCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
