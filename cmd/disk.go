/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/shirou/gopsutil/disk"
	"github.com/spf13/cobra"
)

// diskCmd represents the disk command
var diskCmd = &cobra.Command{
	Use:   "disk",
	Short: "Show disk usage",
	Long: `Show disk usage statistics for the host machine.

This command retrieves disk usage information for all mounted partitions,
including total capacity, used space, and free space. It's intended to be
used by the srmon service for lightweight monitoring and quick checks.

Example:
  srmon disk
`,
	Run: func(cmd *cobra.Command, args []string) {
		per, err := disk.Partitions(false)
		if err != nil {
			fmt.Printf("error getting disk partitions: %v\n", err)
			return
		}
		for _, p := range per {
			usage, err := disk.Usage(p.Mountpoint)
			if err != nil {
				fmt.Printf("error getting disk usage for %s: %v\n", p.Mountpoint, err)
				continue
			}
			fmt.Printf("Mountpoint: %s, Total: %.2f GB, Free: %.2f GB, Used: %.2f GB, UsedPercent: %.2f%%\n", p.Mountpoint, float64(usage.Total)/1024/1024/1024, float64(usage.Free)/1024/1024/1024, float64(usage.Used)/1024/1024/1024, usage.UsedPercent)
		}
	},
}

func init() {
	rootCmd.AddCommand(diskCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// diskCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// diskCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
