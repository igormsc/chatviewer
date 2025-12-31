package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Loader struct {
	Conversations map[string]*Conversation
	DataDir       string
}

func NewLoader(dataDir string) *Loader {
	return &Loader{
		Conversations: make(map[string]*Conversation),
		DataDir:       dataDir,
	}
}

func (l *Loader) LoadAll() (int, []string, error) {
	var warnings []string
	loadedCount := 0

	entries, err := os.ReadDir(l.DataDir)
	if err != nil {
		return 0, warnings, fmt.Errorf("error reading data directory: %v", err)
	}

	files := make([]fs.FileInfo, 0, len(entries))
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			return 0, warnings, fmt.Errorf("error reading data directory: %v", err)
		}
		files = append(files, info)
	}

	for _, file := range files {
		if !strings.HasSuffix(strings.ToLower(file.Name()), ".json") {
			warnings = append(warnings, fmt.Sprintf("Skipping non-JSON file: %s", file.Name()))
			continue
		}

		filePath := filepath.Join(l.DataDir, file.Name())
		convs, warning, err := l.loadFile(filePath)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("Error loading %s: %v", file.Name(), err))
			continue
		}

		if warning != "" {
			warnings = append(warnings, warning)
		}

		for _, conv := range convs {
			existing, exists := l.Conversations[conv.ID]
			if !exists {
				l.Conversations[conv.ID] = conv
				loadedCount++
			} else {
				if conv.UpdatedAt.After(existing.UpdatedAt) {
					l.Conversations[conv.ID] = conv
					warnings = append(warnings,
						fmt.Sprintf("Updated conversation '%s' with newer version from %s",
							conv.Title, file.Name()))
				} else if conv.UpdatedAt.Equal(existing.UpdatedAt) {
					if len(conv.Mapping) > len(existing.Mapping) {
						l.Conversations[conv.ID] = conv
						warnings = append(warnings,
							fmt.Sprintf("Updated conversation '%s' with longer version from %s",
								conv.Title, file.Name()))
					}
				}
			}
		}
	}

	return loadedCount, warnings, nil
}

func (l *Loader) loadFile(filePath string) ([]*Conversation, string, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, "", fmt.Errorf("error reading file: %v", err)
	}

	var conversations []*Conversation
	err = json.Unmarshal(data, &conversations)
	if err != nil {
		var singleConv Conversation
		if err2 := json.Unmarshal(data, &singleConv); err2 != nil {
			return nil, "", fmt.Errorf("invalid JSON format: expected array or single conversation")
		}
		conversations = []*Conversation{&singleConv}
	}

	for _, conv := range conversations {
		conv.FilePath = filePath
		conv.LinearizedMessages = LinearizeConversation(conv)
	}

	warning := ""
	if len(conversations) == 0 {
		warning = fmt.Sprintf("File %s contained no conversations", filepath.Base(filePath))
	}

	return conversations, warning, nil
}

func (l *Loader) GetConversation(id string) (*Conversation, bool) {
	conv, exists := l.Conversations[id]
	return conv, exists
}

func (l *Loader) ListConversations() []*Conversation {
	conversations := make([]*Conversation, 0, len(l.Conversations))
	for _, conv := range l.Conversations {
		conversations = append(conversations, conv)
	}

	sort.Slice(conversations, func(i, j int) bool {
		titleI := strings.ToLower(conversations[i].Title)
		titleJ := strings.ToLower(conversations[j].Title)
		return titleI < titleJ
	})

	return conversations
}
