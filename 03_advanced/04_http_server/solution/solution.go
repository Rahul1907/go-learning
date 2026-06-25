package main

import (
	"encoding/json"
	"net/http"
)

// Task represents a todo task.
type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

// Global in-memory list of tasks
var taskList []Task

// TaskHandler handles requests to /tasks.
func TaskHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		// Return JSON representation of tasks
		json.NewEncoder(w).Encode(taskList)

	case http.MethodPost:
		var t Task
		err := json.NewDecoder(r.Body).Decode(&t)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		t.ID = len(taskList) + 1
		taskList = append(taskList, t)

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(t)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
