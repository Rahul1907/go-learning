package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestTaskHandler_GET_Empty(t *testing.T) {
	taskList = []Task{} // Reset global database

	req, err := http.NewRequest("GET", "/tasks", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(TaskHandler)

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("status code = %v; want %v", rr.Code, http.StatusOK)
	}

	contentType := rr.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Content-Type = %q; want \"application/json\"", contentType)
	}

	var got []Task
	err = json.Unmarshal(rr.Body.Bytes(), &got)
	if err != nil {
		t.Fatalf("could not unmarshal JSON: %v", err)
	}

	if len(got) != 0 {
		t.Errorf("got %d tasks; want 0", len(got))
	}
}

func TestTaskHandler_POST_and_GET(t *testing.T) {
	taskList = []Task{} // Reset global database

	// 1. Send POST request
	taskJSON := []byte(`{"title":"Learn Go Testing"}`)
	reqPost, err := http.NewRequest("POST", "/tasks", bytes.NewBuffer(taskJSON))
	if err != nil {
		t.Fatal(err)
	}

	rrPost := httptest.NewRecorder()
	handler := http.HandlerFunc(TaskHandler)

	handler.ServeHTTP(rrPost, reqPost)

	if rrPost.Code != http.StatusCreated {
		t.Errorf("POST status code = %v; want %v", rrPost.Code, http.StatusCreated)
	}

	var createdTask Task
	err = json.Unmarshal(rrPost.Body.Bytes(), &createdTask)
	if err != nil {
		t.Fatalf("could not unmarshal POST response: %v", err)
	}

	if createdTask.ID != 1 {
		t.Errorf("created task ID = %d; want 1", createdTask.ID)
	}
	if createdTask.Title != "Learn Go Testing" {
		t.Errorf("created task Title = %q; want \"Learn Go Testing\"", createdTask.Title)
	}

	// 2. Send GET request to verify the task is saved
	reqGet, err := http.NewRequest("GET", "/tasks", nil)
	if err != nil {
		t.Fatal(err)
	}

	rrGet := httptest.NewRecorder()
	handler.ServeHTTP(rrGet, reqGet)

	if rrGet.Code != http.StatusOK {
		t.Errorf("GET status code = %v; want %v", rrGet.Code, http.StatusOK)
	}

	var gotList []Task
	err = json.Unmarshal(rrGet.Body.Bytes(), &gotList)
	if err != nil {
		t.Fatalf("could not unmarshal GET response: %v", err)
	}

	wantList := []Task{
		{ID: 1, Title: "Learn Go Testing"},
	}

	if !reflect.DeepEqual(gotList, wantList) {
		t.Errorf("got list %v; want %v", gotList, wantList)
	}
}

func TestTaskHandler_MethodNotAllowed(t *testing.T) {
	req, err := http.NewRequest("PUT", "/tasks", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(TaskHandler)

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Errorf("status code = %v; want %v", rr.Code, http.StatusMethodNotAllowed)
	}
}
