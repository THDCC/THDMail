package main

import (
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"
)

type Message struct {
	ID      int64  `json:"id"`
	From    string `json:"from"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

var (
	mu       sync.Mutex
	dataFile = "messages.json"
)

func loadMessages() []Message {
	data, err := os.ReadFile(dataFile)
	if err != nil {
		return []Message{}
	}
	var msgs []Message
	json.Unmarshal(data, &msgs)
	return msgs
}

func saveMessages(msgs []Message) {
	data, _ := json.MarshalIndent(msgs, "", "  ")
	os.WriteFile(dataFile, data, 0644)
}

func handleMessages(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case "GET":
		json.NewEncoder(w).Encode(loadMessages())

	case "POST":
		var msg Message
		json.NewDecoder(r.Body).Decode(&msg)
		msg.ID = time.Now().UnixNano()
		msgs := append(loadMessages(), msg)
		saveMessages(msgs)
		json.NewEncoder(w).Encode(msg)

	case "DELETE":
		id, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
		var updated []Message
		for _, m := range loadMessages() {
			if m.ID != id {
				updated = append(updated, m)
			}
		}
		saveMessages(updated)
		w.WriteHeader(http.StatusOK)
	}
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html")
	})
	http.HandleFunc("/api/messages", handleMessages)
	http.ListenAndServe(":8080", nil)
}
