package botbackend

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	dbmanage "github.com/chinapat317/SamDang/db-manage"
	"github.com/gin-gonic/gin"
)

const sampleBOQ = `{
	"section1":{"section_name":"งานพื้น","room":{
		"room1":{"room_name":"ห้องโถง","task":{
			"task2":{"task_name":"ทาสี","status":"เสร็จแล้ว"},
			"task1":{"task_name":"ปูพื้นไม้","status":"ยังไม่เสร็จ"}
		}},
		"room2":{"room_name":"ห้องน้ำ","task":{
			"task1":{"task_name":"ปูกระเบื้อง","status":"รอตรวจ"}
		}}
	}},
	"section2":{"section_name":"งานไฟ","room":{
		"room1":{"room_name":"ห้องโถง","task":{
			"task1":{"task_name":"ติดไฟ","status":"ยังไม่เสร็จ"}
		}}
	}}
}`

func TestUploadBOQ(t *testing.T) {
	want := []dbmanage.BOQTask{
		{TaskName: "ปูพื้นไม้", Section: "งานพื้น", Room: "ห้องโถง", Status: "ยังไม่เสร็จ"},
		{TaskName: "ทาสี", Section: "งานพื้น", Room: "ห้องโถง", Status: "เสร็จแล้ว"},
		{TaskName: "ปูกระเบื้อง", Section: "งานพื้น", Room: "ห้องน้ำ", Status: "รอตรวจ"},
		{TaskName: "ติดไฟ", Section: "งานไฟ", Room: "ห้องโถง", Status: "ยังไม่เสร็จ"},
	}
	const auth = "Bearer test-key"
	const contentType = "application/json; charset=utf-8"
	for _, tc := range []struct {
		name, key, header, media, body string
		status                         int
	}{
		{"valid", "test-key", auth, contentType, sampleBOQ, 201},
		{"disabled", "", auth, contentType, sampleBOQ, 503},
		{"missing auth", "test-key", "", contentType, sampleBOQ, 401},
		{"wrong key", "test-key", "Bearer bad", contentType, sampleBOQ, 401},
		{"wrong content type", "test-key", auth, "text/plain", sampleBOQ, 415},
		{"too large", "test-key", auth, contentType, strings.Repeat(" ", maxBOQBytes+1), 413},
		{"empty", "test-key", auth, contentType, "{}", 400},
		{"malformed", "test-key", auth, contentType, sampleBOQ + "{}", 400},
		{"missing room", "test-key", auth, contentType, strings.Replace(sampleBOQ, "room2", "room3", 1), 400},
		{"blank task in last section", "test-key", auth, contentType, strings.Replace(sampleBOQ, "ติดไฟ", " ", 1), 400},
		{"missing status", "test-key", auth, contentType, strings.Replace(sampleBOQ, "รอตรวจ", "", 1), 400},
		{"database failure", "test-key", auth, contentType, sampleBOQ, 500},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			router := gin.New()
			router.POST("/api/boq", UploadBOQ(tc.key, func(_ context.Context, tasks []dbmanage.BOQTask) error {
				calls++
				if !slices.Equal(tasks, want) {
					t.Fatalf("unexpected tasks: %+v", tasks)
				}
				if tc.status == 500 {
					return errors.New("database offline")
				}
				return nil
			}))
			req := httptest.NewRequest(http.MethodPost, "/api/boq", strings.NewReader(tc.body))
			req.Header.Set("Authorization", tc.header)
			req.Header.Set("Content-Type", tc.media)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			if w.Code != tc.status {
				t.Fatalf("got %d, want %d: %s", w.Code, tc.status, w.Body)
			}
			if w.Code == 201 && w.Body.String() != `{"inserted":4}` {
				t.Errorf("unexpected response: %s", w.Body)
			}
			wantCalls := 0
			if tc.status == 201 || tc.status == 500 {
				wantCalls = 1
			}
			if calls != wantCalls {
				t.Fatalf("got %d inserts, want %d", calls, wantCalls)
			}
		})
	}
}
