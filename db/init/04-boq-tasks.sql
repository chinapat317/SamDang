\connect "AppDB"

CREATE TABLE IF NOT EXISTS boq_tasks (
  task_id    BIGSERIAL PRIMARY KEY,
  task_name  TEXT NOT NULL,
  section    TEXT NOT NULL,
  room       TEXT NOT NULL,
  status     TEXT NOT NULL
);
