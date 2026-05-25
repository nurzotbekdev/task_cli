/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"strings"
	"task_cli/services"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var file string

// exportCmd represents the export command
var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		service := services.NewTaskService()

		if strings.TrimSpace(file) == "" {
			color.Red("ERROR: File name is empty")
			return
		}

		if err := service.Export(file); err != nil {
			color.Red("ERROR: Failed to export task")
			return
		}

		color.Green("SUCCESS: Export completed")
	},
}

func init() {
	exportCmd.Flags().StringVarP(&file, "file", "f", "", "output file name")
	rootCmd.AddCommand(exportCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// exportCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// exportCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
