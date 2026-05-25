package helper

import (
	"os"
	"task_cli/schemas"

	"github.com/jedib0t/go-pretty/v6/table"
)

func PrintTasks(tasks []schemas.TaskResponse) {
	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.AppendHeader(table.Row{"Id", "Title", "Status", "Priority", "CreatedAt"})

	for _, task := range tasks {
		t.AppendRow(table.Row{
			task.ID,
			task.Title,
			task.Status,
			FormatPriority(task.Priority),
			task.CreatedAt.Format("2006-01-02 15:04"),
		})
	}

	t.SetStyle(table.StyleDefault)
	t.Render()
}

func PrintStats(stats *schemas.StatsResponse) {
	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)

	t.AppendHeader(table.Row{"Metric Category", "Task Count"})

	t.AppendRows([]table.Row{
		{"Total Tasks", stats.TotalTasks},
		{"Done Tasks", stats.DoneTasks},
		{"Pending Tasks", stats.PendingTasks},
	})

	t.AppendSeparator()

	t.AppendRows([]table.Row{
		{"High Priority", stats.HighPriority},
		{"Medium Priority", stats.MediumPriority},
		{"Low Priority", stats.LowPriority},
	})

	t.SetStyle(table.StyleDefault)
	t.Render()
}
