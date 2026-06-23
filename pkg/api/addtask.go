package api

import (
	"encoding/json"
	"net/http"
	"time"

	"Final-Project/pkg/db"
)

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}

	if task.Title == "" {
		writeJSON(w, map[string]any{"error": "title is empty"})
		return
	}

	now := time.Now()

	if task.Date == "" {
		task.Date = now.Format(dateFormat)
	}

	if _, err := time.Parse(dateFormat, task.Date); err != nil {
		writeJSON(w, map[string]any{"error": "invalid date format"})
		return
	}

	var (
		next string
		err  error
	)

	if task.Repeat != "" {
		next, err = NextDate(now, task.Date, task.Repeat)
		if err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
	}

	today := now.Format(dateFormat)
	if task.Date < today {
		if task.Repeat == "" {
			task.Date = today
		} else {
			task.Date = next
		}
	}

	id, err := db.AddTask(&task)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, map[string]any{"id": id})
}
