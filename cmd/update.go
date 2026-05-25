/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"errors"
	"task_cli/services"
	"task_cli/validators"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

// updateCmd represents the update command
var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		service := services.NewTaskService()

		if id == 0 {
			color.Red("ERROR: Please provide a valid task ID.")
			return
		}

		var pTitle, pStatus, pPriority *string

		if cmd.Flags().Changed("title") {
			pTitle = &title
		}
		if cmd.Flags().Changed("status") {
			pStatus = &status
		}
		if cmd.Flags().Changed("priority") {
			pPriority = &priority
		}

		if err := validators.TaskUpdateValidator(pTitle, pStatus, pPriority); err != nil {
			color.Red("ERROR: %v", err)
			return
		}

		if err := service.Update(id, title, status, priority); err != nil {
			if errors.Is(err, services.ErrTaskNotFound) {
				color.Red("ERROR: %v", err)
				return
			}

			if errors.Is(err, services.ErrNothingUpdate) {
				color.Yellow("NOTICE: %v", err)
				return
			}

			color.Red("ERROR: Failed to update task")
			return
		}

		color.Green("SUCCESS: Task updated successfully!")
	},
}

func init() {
	updateCmd.Flags().UintVarP(&id, "id", "i", 0, "task id")
	updateCmd.Flags().StringVarP(&title, "title", "t", "", "task title")
	updateCmd.Flags().StringVarP(&status, "status", "s", "", "task status")
	updateCmd.Flags().StringVarP(&priority, "priority", "p", "", "task priotity")
	rootCmd.AddCommand(updateCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// updateCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// updateCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
