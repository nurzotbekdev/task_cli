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

// searchCmd represents the search command
var searchCmd = &cobra.Command{
	Use:   "search",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		service := services.NewTaskService()

		tasks, err := service.Search(title, status, priority)
		if err != nil {
			color.Red("ERROR: Failed to execute search")
			return
		}

		if len(tasks) == 0 {
			color.Yellow("NOTICE: No tasks matched your search criteria.")
			return
		}

		helper.PrintTasks(tasks)
	},
}

func init() {
	searchCmd.Flags().StringVarP(&title, "title", "t", "", "search by title")
	searchCmd.Flags().StringVarP(&status, "status", "s", "", "filter by status")
	searchCmd.Flags().StringVarP(&priority, "priority", "p", "", "filter by priotity")

	rootCmd.AddCommand(searchCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// searchCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// searchCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
