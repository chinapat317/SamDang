package dbmanage

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"
)

func InsertBOQTasks(ctx context.Context, db *sql.DB, tasks []BOQTask) error {
	data, err := json.Marshal(tasks)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// A single statement keeps each upload atomic, including large workbooks.
	_, err = db.ExecContext(ctx, `
		INSERT INTO boq_tasks (task_name, section, room, status)
		SELECT task_name, section, room, status
		FROM jsonb_to_recordset($1::jsonb)
			AS rows(task_name text, section text, room text, status text)
	`, string(data))
	return err
}
