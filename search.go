package main

import (
	"sort"
	"strings"
)

type SearchResult struct {
	ConversationID    string
	ConversationTitle string
	MessageIndex      int
	Role              string
	Content           string
	Model             string
	Timestamp         string
	MatchedText       string
	Score             int
}

func (l *Loader) Search(query string) []SearchResult {
	var results []SearchResult

	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return results
	}

	for _, conv := range l.Conversations {
		if strings.Contains(strings.ToLower(conv.Title), query) {
			results = append(results, SearchResult{
				ConversationID:    conv.ID,
				ConversationTitle: conv.Title,
				MessageIndex:      -1,
				Role:              "title",
				Content:           "",
				Model:             "",
				Timestamp:         conv.UpdatedAt.Format("2006-01-02"),
				MatchedText:       highlightMatch(conv.Title, query),
				Score:             100,
			})
		}

		for i, msg := range conv.LinearizedMessages {
			lowerContent := ""
			for _, c := range msg.Fragments {
				lowerContent += strings.ToLower(c.Content)
			}
			if strings.Contains(lowerContent, query) {
				score := 50 - i
				if msg.Role == "user" {
					score += 20
				}

				matchedText := extractMatchWithContext(lowerContent, query, 100)

				results = append(results, SearchResult{
					ConversationID:    conv.ID,
					ConversationTitle: conv.Title,
					MessageIndex:      i,
					Role:              msg.Role,
					Content:           lowerContent,
					Model:             msg.Model,
					Timestamp:         msg.Timestamp.Format("2006-01-02 15:04"),
					MatchedText:       highlightMatch(matchedText, query),
					Score:             score,
				})
			}
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	return results
}

func highlightMatch(text, query string) string {

	lowerText := strings.ToLower(text)
	lowerQuery := strings.ToLower(query)

	var result strings.Builder
	start := 0

	for {
		idx := strings.Index(lowerText[start:], lowerQuery)
		if idx == -1 {
			result.WriteString(text[start:])
			break
		}

		actualIdx := start + idx
		result.WriteString(text[start:actualIdx])
		result.WriteString(StyleBold + ColorBrightYellow)
		result.WriteString(text[actualIdx : actualIdx+len(query)])
		result.WriteString(ColorReset)

		start = actualIdx + len(query)
	}

	return result.String()
}

func extractMatchWithContext(text, query string, contextChars int) string {
	lowerText := strings.ToLower(text)
	lowerQuery := strings.ToLower(query)

	idx := strings.Index(lowerText, lowerQuery)
	if idx == -1 {
		return truncate(text, contextChars*2)
	}

	start := max(idx-contextChars, 0)

	end := idx + len(query) + contextChars
	if end > len(text) {
		end = len(text)
	}

	result := ""
	if start > 0 {
		result = "..."
	}

	result += text[start:end]

	if end < len(text) {
		result += "..."
	}

	return result
}

func (l *Loader) AdvancedSearch(query string, filters map[string]string) []SearchResult {
	results := l.Search(query)

	if len(filters) == 0 {
		return results
	}

	var filtered []SearchResult

	for _, result := range results {
		matches := true

		if role, ok := filters["role"]; ok && result.Role != role && result.Role != "title" {
			matches = false
		}

		if model, ok := filters["model"]; ok && result.Model != model {
			matches = false
		}

		if matches {
			filtered = append(filtered, result)
		}
	}

	return filtered
}

func (l *Loader) SearchConversations(query string) []*Conversation {
	var results []*Conversation
	query = strings.ToLower(strings.TrimSpace(query))

	for _, conv := range l.Conversations {
		if strings.Contains(strings.ToLower(conv.Title), query) {
			results = append(results, conv)
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return strings.ToLower(results[i].Title) < strings.ToLower(results[j].Title)
	})

	return results
}
