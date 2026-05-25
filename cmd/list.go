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
	status string
	all    bool
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		service := services.NewTaskService()
		tasks, err := service.List(status, all)
		if err != nil {
			color.Red("ERROR: Failed to retrieve task list")
			return
		}

		if len(tasks) == 0 {
			color.Red("ERROR: No tasks found")
			return
		}

		helper.PrintTasks(tasks)
	},
}

func init() {
	listCmd.Flags().StringVarP(&status, "status", "s", "", "filter by status")
	listCmd.Flags().BoolVarP(&all, "all", "a", false, "show all tasks")
	rootCmd.AddCommand(listCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// listCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// listCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
