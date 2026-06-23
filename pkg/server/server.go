package server

import (
	"Final-Project/pkg/api"
	"net/http"
	"os"
)

func Run() error {
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	api.Init()

	mux := http.NewServeMux()

	mux.HandleFunc("/api/nextdate", api.NextDateHandler)
	mux.HandleFunc("/api/task", api.TaskHandler)
	mux.HandleFunc("/api/tasks", api.TasksHandler)
	mux.HandleFunc("/api/task/done", api.DoneHandler)
	mux.Handle("/", http.FileServer(http.Dir("./web")))

	return http.ListenAndServe(":"+port, mux)
}
