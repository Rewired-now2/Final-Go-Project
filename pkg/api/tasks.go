package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"Final-Project/pkg/db"
)

type taskOut struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func TasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, map[string]any{"error": "method not allowed"})
		return
	}

	tasks, err := db.Tasks(50)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}

	if tasks == nil {
		tasks = []*db.Task{}
	}

	out := make([]taskOut, 0, len(tasks))

	for _, t := range tasks {
		out = append(out, taskOut{
			ID:      strconv.FormatInt(t.ID, 10),
			Date:    t.Date,
			Title:   t.Title,
			Comment: t.Comment,
			Repeat:  t.Repeat,
		})
	}

	writeJSON(w, map[string]any{
		"tasks": out,
	})
}
func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, map[string]any{"error": "Не указан идентификатор"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeJSON(w, map[string]any{"error": "Задача не найдена"})
		return
	}

	writeJSON(w, task)
}

func editTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}

	if task.ID == 0 {
		writeJSON(w, map[string]any{"error": "Не указан идентификатор"})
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
	if task.Repeat != "" {
		if _, err := NextDate(now, task.Date, task.Repeat); err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
	}
	if err := db.UpdateTask(&task); err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, map[string]any{})
}
