package main

import (
	"fmt"
	"os"
	"strings"
	"sync"
)

func loadFile(filepath string) (string, error) {
	content, err := os.ReadFile(filepath)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func getFirstLetter(title string) string {
	if title == "" {
		return ""
	}
	for _, r := range title {
		return strings.ToUpper(string(r))
	}

	return ""
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

var cache = struct {
	sync.RWMutex
	m map[string][]byte
}{m: make(map[string][]byte)}

func loadCachedFile(path string) ([]byte, error) {
	cache.RLock()
	content, found := cache.m[path]
	cache.RUnlock()

	if found {
		return content, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("file read error %q: %v", path, err)
	}

	cache.Lock()
	defer cache.Unlock()
	cache.m[path] = data

	return data, nil
}
