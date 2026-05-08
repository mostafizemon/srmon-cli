/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/spf13/cobra"
)

// cpuCmd represents the cpu command
var cpuCmd = &cobra.Command{
	Use:   "cpu",
	Short: "Show CPU usage",
	Long: `Show CPU usage for the host machine.

This command samples CPU utilization for each logical core and prints
per-core percentages plus the overall average. It's intended to be used
by the srmon service for lightweight monitoring and quick checks.

Example:
  srmon cpu
`,
	Run: func(cmd *cobra.Command, args []string) {
		// sample CPU usage over 1 second
		per, err := cpu.Percent(time.Second, true)
		if err != nil {
			fmt.Printf("error getting CPU percent: %v\n", err)
			return
		}
		if len(per) == 0 {
			fmt.Println("no CPU data available")
			return
		}
		var sum float64
		for i, p := range per {
			fmt.Printf("CPU%d: %.2f%%\n", i, p)
			sum += p
		}
		avg := sum / float64(len(per))
		fmt.Printf("Average CPU: %.2f%%\n", avg)
	},
}

func init() {
	rootCmd.AddCommand(cpuCmd)
}
