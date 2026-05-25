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

// deleteCmd represents the delete command
var deleteCmd = &cobra.Command{
	Use:   "delete",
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

		if err := service.Delete(id); err != nil {
			if errors.Is(err, services.ErrTaskNotFound) {
				color.Red("ERROR: %v", err)
				return
			}

			color.Red("ERROR: Failed to delete task")
			return
		}

		color.Green("SUCCESS: Task status deleted successfully!")
	},
}

func init() {
	deleteCmd.Flags().UintVarP(&id, "id", "i", 0, "task id")
	rootCmd.AddCommand(deleteCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// deleteCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// deleteCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
