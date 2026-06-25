# Module 17: HTTP Server & JSON REST API 🌐

Go's standard library comes with a production-ready HTTP server (`net/http`) and first-class support for JSON marshalling and unmarshalling (`encoding/json`).

## Concepts

### 1. Simple HTTP Server
You can register handler functions using `http.HandleFunc` and start the server with `http.ListenAndServe`:
```go
import "net/http"

func helloHandler(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("Hello, Web!"))
}

func main() {
    http.HandleFunc("/hello", helloHandler)
    http.ListenAndServe(":8080", nil)
}
```
- `http.ResponseWriter`: Used to write the HTTP status code, headers, and body back to the client.
- `*http.Request`: Contains the client request parameters, headers, URL, and request body.

### 2. JSON Marshalling and Unmarshalling
Go uses structural tags to control how structs map to JSON keys:
```go
import "encoding/json"

type User struct {
    Name  string `json:"name"`
    Email string `json:"email"`
}

// Marshalling (Struct -> JSON bytes):
user := User{Name: "Alice", Email: "alice@example.com"}
jsonData, _ := json.Marshal(user)

// Unmarshalling (JSON bytes -> Struct):
var decodedUser User
json.Unmarshal(jsonData, &decodedUser)
```

---

## Your Task

1. Open [exercise.go](file:///c:/temp/go-learning/03_advanced/04_http_server/exercise.go).
2. Complete the tasks marked with `TODO`:
   - Define a `Task` struct with `ID` (int, JSON tag `"id"`) and `Title` (string, JSON tag `"title"`).
   - Implement `TaskHandler(w http.ResponseWriter, r *http.Request)` to manage an in-memory task database (`taskList`):
     - **`GET`**: Marshal the global `taskList` slice to JSON and write it to `w` with Content-Type header set to `"application/json"`.
     - **`POST`**: Decode a new task from `r.Body` using `json.NewDecoder`. Assign it a unique ID (based on the length of the list plus 1 or an auto-incrementing integer), append it to the global `taskList`, and write the created task as JSON to `w` with status `http.StatusCreated` (201).
     - **Other Methods**: Write a status code `http.StatusMethodNotAllowed` (405).
3. Run the unit tests:
   ```bash
   go test -v
   ```
