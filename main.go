/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package main

import (
	"task_cli/cmd"
	"task_cli/config"
)

func main() {
	config.DatabaseConfig()

	cmd.Execute()
}
