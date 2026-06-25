package mathutils

// Add adds two integers.
func Add(a, b int) int {
	return a + b
}

// subtract is unexported (private).
func subtract(a, b int) int {
	return a - b
}

// Config represents a configuration.
type Config struct {
	AppName string
	apiKey  string
}
