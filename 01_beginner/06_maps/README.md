# Module 06: Maps 🗺️

Maps are Go's built-in associative data structure or hash table, mapping keys to values.

## Concepts

### 1. Declaring and Initializing Maps
- **Using `make`**:
  ```go
  m := make(map[string]int) // Key is string, Value is int
  ```
- **Using a Map Literal**:
  ```go
  m := map[string]int{
      "apple":  2,
      "banana": 5,
  }
  ```

### 2. Operations
- **Insert or Update**:
  ```go
  m["orange"] = 10
  ```
- **Read**:
  ```go
  val := m["apple"] // Returns 2
  missing := m["pear"] // Returns the type's zero value (0 for int)
  ```
- **Check Existence (The "Comma Ok" Idiom)**:
  To distinguish between a key that doesn't exist and a key that exists with a value of 0, check the second return value:
  ```go
  val, exists := m["pear"]
  if exists {
      fmt.Println("Found:", val)
  } else {
      fmt.Println("Not found")
  }
  ```
- **Delete**:
  ```go
  delete(m, "apple") // Safely deletes key "apple" if it exists, or does nothing if it doesn't
  ```

### 3. Iteration
You can iterate over map keys and values with `range`.
**Note:** Map iteration order is randomized and not guaranteed to be consistent across runs.
```go
for key, value := range m {
    fmt.Printf("Key: %s, Value: %d\n", key, value)
}
```

---

## Your Task

1. Open [exercise.go](file:///c:/temp/go-learning/01_beginner/06_maps/exercise.go).
2. Complete the tasks marked with `TODO`:
   - Implement `CountWords(text string) map[string]int` using `strings.Fields(text)` to split words and count the occurrences of each word.
   - Implement `MergeMaps(map1, map2 map[string]int) map[string]int` to merge two maps. If a key is present in both, sum their values.
   - Implement `HasKey(m map[string]string, key string) bool` to check if a key exists using the "comma ok" idiom.
3. Run the unit tests:
   ```bash
   go test -v
   ```
