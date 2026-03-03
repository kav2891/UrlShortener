package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

type App struct {
	shortener *URLShortener
}

func main() {
	app := &App{
		shortener: NewURLShortener(),
	}

	http.HandleFunc("/shorten", app.handleShorten)
	http.HandleFunc("/", app.handleRedirect)

	log.Println("Server started on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func (a *App) handleShorten(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		URL string `json:"url"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	shortID, err := a.shortener.Shorten(req.URL)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	resp := map[string]string{
		"short_url":    shortID,
		"original_url": req.URL,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (a *App) handleRedirect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	shortID := strings.TrimPrefix(r.URL.Path, "/")
	if shortID == "" || shortID == "shorten" {
		http.NotFound(w, r)
		return
	}

	original, err := a.shortener.GetOriginal(shortID)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	http.Redirect(w, r, original, http.StatusFound)
}
