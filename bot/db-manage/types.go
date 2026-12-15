package dbmanage

import (
	"database/sql"
	"time"
)

type GroupInfo struct {
	LineGroupID   string
	LineGroupName string
}

type BOQTask struct {
	TaskName string `json:"task_name"`
	Section  string `json:"section"`
	Room     string `json:"room"`
	Status   string `json:"status"`
}

type GroupTask struct {
	Title          string
	Status         string
	AssignedToName sql.NullString
	DueDate        time.Time
}
