//go:build integration

package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	dbmanage "github.com/chinapat317/SamDang/db-manage"
	"github.com/gin-gonic/gin"
)

// Only use the disposable container created here, never the application's DB_URL.
func newBOQTestDB(t *testing.T) *sql.DB {
	t.Helper()
	password := rand.Text()
	run := exec.Command("docker", "run", "--rm", "-d", "-p", "127.0.0.1::5432",
		"-e", "POSTGRES_DB=AppDB", "-e", "POSTGRES_PASSWORD="+password, "postgres:16-alpine")
	run.Stderr = os.Stderr
	out, err := run.Output()
	if err != nil {
		t.Fatalf("start disposable PostgreSQL: %v", err)
	}
	id := strings.TrimSpace(string(out))
	t.Cleanup(func() {
		if out, err := exec.Command("docker", "rm", "-f", id).CombinedOutput(); err != nil {
			t.Errorf("remove test container %s: %v %s", id, err, out)
		}
	})
	address, err := exec.Command("docker", "port", id, "5432/tcp").Output()
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("pgx", "postgres://postgres:"+password+"@"+strings.TrimSpace(string(address))+"/AppDB?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	for {
		if err := db.PingContext(ctx); err == nil {
			break
		} else if ctx.Err() != nil {
			t.Fatalf("PostgreSQL not ready: %v", err)
		}
		time.Sleep(250 * time.Millisecond)
	}
	schema, err := os.ReadFile("../db/init/04-boq-tasks.sql")
	if err != nil {
		t.Fatal(err)
	}
	migrate := exec.Command("docker", "exec", "-i", id, "psql", "-U", "postgres", "-d", "AppDB", "-v", "ON_ERROR_STOP=1")
	migrate.Stdin = bytes.NewReader(schema)
	if out, err := migrate.CombinedOutput(); err != nil {
		t.Fatalf("create BOQ table: %v %s", err, out)
	}
	return db
}

func TestBOQPostgres(t *testing.T) {
	db := newBOQTestDB(t)
	key := rand.Text()
	router := gin.New()
	registerBOQRoute(router, db, key)
	server := httptest.NewServer(router)
	defer server.Close()
	config := filepath.Join(t.TempDir(), "connector.env")
	if err := os.WriteFile(config, []byte("upload_url="+server.URL+"/api/boq\nsamdang_key="+key+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	home, err := filepath.Abs("../../../samdang_boq_excel_connector")
	if err != nil {
		t.Fatal(err)
	}
	python := filepath.Join(home, ".venv", "bin", "python")
	if runtime.GOOS == "windows" {
		python = filepath.Join(home, ".venv", "Scripts", "python.exe")
	}
	upload := exec.Command(python, "-B", "-c", `
import json, sys, boq, transfer
from pathlib import Path
payload = boq.build_payload(boq.read_boq(Path("example/boq_example.xlsx")))
status = transfer.upload(transfer.json_bytes(payload), Path(sys.argv[1]))
if status != 201:
    raise RuntimeError(status)
print(json.dumps([dict(section=s["section_name"], room=r["room_name"], **task)
    for s in payload.values() for r in s["room"].values() for task in r["task"].values()]))
`, config)
	upload.Dir, upload.Stderr = home, os.Stderr
	data, err := upload.Output()
	if err != nil {
		t.Fatal(err)
	}
	var want []dbmanage.BOQTask
	if err := json.Unmarshal(data, &want); err != nil {
		t.Fatal(err)
	}
	rows, err := db.QueryContext(t.Context(), "SELECT task_id, task_name, section, room, status FROM boq_tasks ORDER BY task_id")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var id int
		var got dbmanage.BOQTask
		if err := rows.Scan(&id, &got.TaskName, &got.Section, &got.Room, &got.Status); err != nil {
			t.Fatal(err)
		}
		if n >= len(want) || id != n+1 || got != want[n] {
			t.Fatalf("unexpected BOQ row %d (task_id %d)", n+1, id)
		}
		n++
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if n == 0 || n != len(want) {
		t.Fatalf("stored %d tasks, expected %d", n, len(want))
	}
	t.Logf("HTTP 201, verified all five columns for %d BOQ tasks", n)
}
