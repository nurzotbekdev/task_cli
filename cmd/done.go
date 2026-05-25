/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"errors"
	"task_cli/services"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var id uint

// doneCmd represents the done command
var doneCmd = &cobra.Command{
	Use:   "done",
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

		if err := service.Done(id); err != nil {
			if errors.Is(err, services.ErrTaskNotFound) {
				color.Red("ERROR: %v", err)
				return
			}

			if errors.Is(err, services.ErrTaskAlreadyDone) {
				color.Yellow("NOTICE: %v", err)
				return
			}

			color.Red("ERROR: Failed to update task status")
			return
		}

		color.Green("SUCCESS: Task status updated to 'done' successfully!")
	},
}

func init() {
	doneCmd.Flags().UintVarP(&id, "id", "i", 0, "task id")
	rootCmd.AddCommand(doneCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// doneCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// doneCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
