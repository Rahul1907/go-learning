package main

import "strings"

// CountWords returns a map containing the count of each word in the text.
func CountWords(text string) map[string]int {
	counts := make(map[string]int)
	words := strings.Fields(text)
	for _, word := range words {
		counts[word]++
	}
	return counts
}

// MergeMaps merges map1 and map2.
func MergeMaps(map1, map2 map[string]int) map[string]int {
	result := make(map[string]int)
	for k, v := range map1 {
		result[k] = v
	}
	for k, v := range map2 {
		result[k] += v
	}
	return result
}

// HasKey checks if the given key exists in the map m.
func HasKey(m map[string]string, key string) bool {
	_, ok := m[key]
	return ok
}
