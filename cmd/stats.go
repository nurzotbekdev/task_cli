/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"task_cli/helper"
	"task_cli/services"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var (
	full bool
)

// statsCmd represents the stats command
var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		service := services.NewTaskService()
		if full {
			stats, err := service.FullStats()
			if err != nil {
				color.Red("ERROR: Failed to fetch full statistics")
				return
			}

			color.Cyan("TASK STATISTICS REPORT\n")
			helper.PrintStats(stats)
			return
		}

		count, err := service.Stats(status, priority)
		if err != nil {
			color.Red("ERROR: Failed to calculate statistics")
			return
		}

		color.Cyan("FILTERED COUNT\n")
		if status != "" {
			color.White("Status  : %s", status)
		}
		if priority != "" {
			color.White("Priority: %s", priority)
		}
		color.Green("Total Found: %d\n", count)
	},
}

func init() {
	statsCmd.Flags().StringVarP(&status, "status", "s", "", "filter by status")
	statsCmd.Flags().StringVarP(&priority, "priority", "p", "", "filter by priority")
	statsCmd.Flags().BoolVarP(&full, "full", "f", false, "show full stats")
	rootCmd.AddCommand(statsCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// statsCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// statsCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
