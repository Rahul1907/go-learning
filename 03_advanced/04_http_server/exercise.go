package main

import (
	"net/http"
)

// TODO: Import necessary packages (e.g., "encoding/json")

// TODO: Define the Task struct with ID (int, json:"id") and Title (string, json:"title")

// Global in-memory list of tasks
var taskList []Task

// TaskHandler handles requests to /tasks.
// - GET: Returns the task list as JSON with Status 200 OK.
// - POST: Decodes a new Task from the request body, sets its ID to len(taskList) + 1,
//         appends it to taskList, and returns the created Task as JSON with Status 201 Created.
// - Any other method: Returns Status 405 Method Not Allowed.
func TaskHandler(w http.ResponseWriter, r *http.Request) {
	// Ensure the "Content-Type" header is set to "application/json" for successful GET/POST responses.
	
	// TODO: Implement the GET, POST, and default cases
}
