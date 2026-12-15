package botbackend

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	dbmanage "github.com/chinapat317/SamDang/db-manage"
	"github.com/gin-gonic/gin"
)

const maxBOQBytes = 1 << 20

// The connector numbers each collection from 1, omitting unselected rows.
func parseBOQ(data []byte) []dbmanage.BOQTask {
	var sections map[string]boqSection
	if !utf8.Valid(data) || json.Unmarshal(data, &sections) != nil || len(sections) == 0 {
		return nil
	}
	var tasks []dbmanage.BOQTask
	for i := 1; i <= len(sections); i++ {
		section := sections["section"+strconv.Itoa(i)]
		if strings.TrimSpace(section.Name) == "" || len(section.Rooms) == 0 {
			return nil
		}
		for j := 1; j <= len(section.Rooms); j++ {
			room := section.Rooms["room"+strconv.Itoa(j)]
			if strings.TrimSpace(room.Name) == "" || len(room.Tasks) == 0 {
				return nil
			}
			for k := 1; k <= len(room.Tasks); k++ {
				task := room.Tasks["task"+strconv.Itoa(k)]
				if strings.TrimSpace(task.Name) == "" || strings.TrimSpace(task.Status) == "" {
					return nil
				}
				tasks = append(tasks, dbmanage.BOQTask{
					TaskName: task.Name, Section: section.Name, Room: room.Name, Status: task.Status,
				})
			}
		}
	}
	return tasks
}

func UploadBOQ(key string, insert func(context.Context, []dbmanage.BOQTask) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		tasks := readBOQ(c, key)
		if tasks == nil {
			return
		}
		if err := insert(c.Request.Context(), tasks); err != nil {
			log.Printf("InsertBOQTasks error: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save BOQ tasks"})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"inserted": len(tasks)})
	}
}

func readBOQ(c *gin.Context, key string) []dbmanage.BOQTask {
	if key == "" {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "BOQ upload is disabled"})
		return nil
	}
	scheme, token, ok := strings.Cut(c.GetHeader("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") || subtle.ConstantTimeCompare([]byte(token), []byte(key)) != 1 {
		c.Header("WWW-Authenticate", "Bearer")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return nil
	}
	if c.ContentType() != "application/json" {
		c.JSON(http.StatusUnsupportedMediaType, gin.H{"error": "expected application/json"})
		return nil
	}
	data, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, maxBOQBytes))
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "BOQ exceeds 1 MiB"})
		return nil
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "could not read BOQ"})
		return nil
	}
	tasks := parseBOQ(data)
	if tasks == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid BOQ payload"})
	}
	return tasks
}
