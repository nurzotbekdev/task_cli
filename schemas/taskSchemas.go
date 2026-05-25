package schemas

import "time"

type TaskResponse struct {
	ID        uint
	Title     string
	Status    string
	Priority  string
	CreatedAt time.Time
}

type StatsResponse struct {
	TotalTasks     int64
	DoneTasks      int64
	PendingTasks   int64
	HighPriority   int64
	MediumPriority int64
	LowPriority    int64
}

type PrettyTime time.Time

func (t PrettyTime) MarshalJSON() ([]byte, error) {
	formatted := time.Time(t).Format("02 Jan 2006 15:04")
	return []byte(`"` + formatted + `"`), nil
}

type TaskExport struct {
	ID        uint       `json:"id"`
	Title     string     `json:"title"`
	Status    string     `json:"status"`
	Priority  string     `json:"priority"`
	CreatedAt PrettyTime `json:"created_at"`
}
