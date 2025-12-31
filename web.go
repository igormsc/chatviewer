package main

import (
	"compress/gzip"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"time"
)

type WebServer struct {
	loader *Loader
	port   string
	tmpl   *template.Template
}

func NewWebServer(loader *Loader, port string) (*WebServer, error) {
	htmlContent, err := loadFile("web/index.html")
	if err != nil {
		return nil, err
	}

	tmpl, err := template.New("index").Parse(htmlContent)
	if err != nil {
		return nil, err
	}

	return &WebServer{
		loader: loader,
		port:   port,
		tmpl:   tmpl,
	}, nil
}

func (ws *WebServer) Start() {
	http.HandleFunc("/", ws.handleIndex)
	http.HandleFunc("/static/", ws.handleStatic)
	http.HandleFunc("/api/conversations", ws.handleConversationsAPI)
	http.HandleFunc("/api/conversation/", ws.handleConversationAPI)
	http.HandleFunc("/api/stats", ws.handleStatsAPI)

	addr := ":" + ws.port
	log.Printf("Web server listening on http://localhost%s", addr)

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Failed to start web server: %v", err)
	}
}

func (ws *WebServer) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	data := struct {
		Title       string
		TotalConvs  int
		LastUpdated string
	}{
		Title:       "DeepSeek Chat Viewer",
		TotalConvs:  len(ws.loader.Conversations),
		LastUpdated: time.Now().Format("2006-01-02 15:04:05"),
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := ws.tmpl.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (ws *WebServer) handleConversationsAPI(w http.ResponseWriter, r *http.Request) {
	conversations := ws.loader.ListConversations()

	type ConversationSummary struct {
		ID           string `json:"id"`
		Title        string `json:"title"`
		UpdatedAt    string `json:"updated_at"`
		MessageCount int    `json:"message_count"`
		HasThinking  bool   `json:"has_thinking"`
		FirstLetter  string `json:"first_letter"`
	}

	summaries := make([]ConversationSummary, 0, len(conversations))
	for _, conv := range conversations {
		hasThinking := false
		for _, msg := range conv.LinearizedMessages {
			if msg.Model == "deepseek-reasoner" {
				hasThinking = true
				break
			}
		}

		summaries = append(summaries, ConversationSummary{
			ID:           conv.ID,
			Title:        conv.Title,
			UpdatedAt:    conv.UpdatedAt.Format("2006-01-02 15:04"),
			MessageCount: len(conv.LinearizedMessages),
			HasThinking:  hasThinking,
			FirstLetter:  getFirstLetter(conv.Title),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(summaries)
}

func (ws *WebServer) handleConversationAPI(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	id := pathParts[3]
	conv, exists := ws.loader.GetConversation(id)
	if !exists {
		http.Error(w, "Conversation not found", http.StatusNotFound)
		return
	}

	type WebMessage struct {
		ID        int        `json:"id"`
		Role      string     `json:"role"`
		Emoji     string     `json:"emoji"`
		Content   string     `json:"content"`
		Model     string     `json:"model"`
		Timestamp string     `json:"timestamp"`
		Fragments []Fragment `json:"fragments,omitempty"`
		HasImages bool       `json:"has_images"`
		Color     string     `json:"color"`
	}

	type WebConversation struct {
		ID         string       `json:"id"`
		Title      string       `json:"title"`
		InsertedAt string       `json:"inserted_at"`
		UpdatedAt  string       `json:"updated_at"`
		Messages   []WebMessage `json:"messages"`
		Stats      struct {
			UserMessages      int `json:"user_messages"`
			AssistantMessages int `json:"assistant_messages"`
			ThinkingMessages  int `json:"thinking_messages"`
			TotalWords        int `json:"total_words"`
		} `json:"stats"`
	}

	wc := WebConversation{
		ID:         conv.ID,
		Title:      conv.Title,
		InsertedAt: conv.InsertedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:  conv.UpdatedAt.Format("2006-01-02 15:04:05"),
		Messages:   make([]WebMessage, 0, len(conv.LinearizedMessages)),
	}

	wordCount := 0
	for i, msg := range conv.LinearizedMessages {
		emoji := "•"
		color := "#666666"
		switch msg.Role {
		case "user":
			emoji = "👤"
			color = "#10B981"
		case "assistant":
			emoji = "🤖"
			color = "#3B82F6"
		case "thinking":
			emoji = "💭"
			color = "#8B5CF6"
		}

		switch msg.Role {
		case "user":
			wc.Stats.UserMessages++
		case "assistant":
			wc.Stats.AssistantMessages++
		case "thinking":
			wc.Stats.ThinkingMessages++
		}

		wm := WebMessage{
			ID:        i + 1,
			Role:      msg.Role,
			Emoji:     emoji,
			Model:     msg.Model,
			Timestamp: msg.Timestamp.Format("2006-01-02 15:04:05"),
			Fragments: msg.Fragments,
			HasImages: false,
			Color:     color,
		}
		wc.Messages = append(wc.Messages, wm)
		for _, f := range msg.Fragments {
			wordCount += len(strings.Fields(f.Content))
		}
	}

	wc.Stats.TotalWords = wordCount

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(wc)
}

func (ws *WebServer) handleStatsAPI(w http.ResponseWriter, r *http.Request) {
	conversations := ws.loader.ListConversations()

	type Stats struct {
		TotalConversations int      `json:"total_conversations"`
		TotalMessages      int      `json:"total_messages"`
		TotalWords         int      `json:"total_words"`
		FirstConversation  string   `json:"first_conversation"`
		LastConversation   string   `json:"last_conversation"`
		ModelsUsed         []string `json:"models_used"`
	}

	stats := Stats{
		TotalConversations: len(conversations),
		ModelsUsed:         []string{"deepseek-chat", "deepseek-reasoner"},
	}

	if len(conversations) > 0 {
		earliest := conversations[0]
		latest := conversations[0]
		for _, conv := range conversations {
			stats.TotalMessages += len(conv.LinearizedMessages)
			if conv.InsertedAt.Before(earliest.InsertedAt) {
				earliest = conv
			}
			if conv.UpdatedAt.After(latest.UpdatedAt) {
				latest = conv
			}
		}

		stats.FirstConversation = earliest.InsertedAt.Format("2006-01-02")
		stats.LastConversation = latest.UpdatedAt.Format("2006-01-02")
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func (ws *WebServer) handleStatic(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/"), "/")
	if len(pathParts) < 2 || pathParts[0] != "static" {
		http.NotFound(w, r)
		return
	}

	cleanedPath := filepath.Join("web/", pathParts[1])
	info, err := os.Stat(cleanedPath)
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		log.Printf("file not found: %s\n", cleanedPath)
		return
	}

	contentType := "text/html"
	switch ext := filepath.Ext(cleanedPath); ext {
	case ".js":
		contentType = "application/javascript; charset=utf-8"
	case ".css":
		contentType = "text/css; charset=utf-8"
	default:
		contentType = http.DetectContentType([]byte{})
	}

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=3600")

	content, err := loadCachedFile(cleanedPath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		log.Println(err)
		return
	}

	var writer io.Writer = w
	if acceptEncoding := r.Header.Get("Accept-Encoding"); strings.Contains(acceptEncoding, "gzip") {
		gz := gzip.NewWriter(w)
		defer gz.Close()
		writer = gz
		w.Header().Set("Content-Encoding", "gzip")
	}

	_, err = writer.Write(content)
	if err != nil {
		http.Error(w, "server error:", http.StatusInternalServerError)
		log.Println(err)
		return
	}
}
