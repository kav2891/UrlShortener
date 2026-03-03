package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func setupApp() *App {
	return &App{
		shortener: NewURLShortener(),
	}
}

func TestHandleShorten(t *testing.T) {
	app := setupApp()

	tests := []struct {
		name       string
		body       interface{}
		statusCode int
	}{
		{"валидный запрос", map[string]string{"url": "http://example.com"}, http.StatusOK},
		{"невалидный URL", map[string]string{"url": "invalid"}, http.StatusBadRequest},
		{"некорректный JSON", "invalid-json", http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var reqBody []byte
			if str, ok := tt.body.(string); ok {
				reqBody = []byte(str)
			} else {
				reqBody, _ = json.Marshal(tt.body)
			}

			req := httptest.NewRequest(http.MethodPost, "/shorten", bytes.NewReader(reqBody))
			w := httptest.NewRecorder()

			app.handleShorten(w, req)

			if w.Code != tt.statusCode {
				t.Errorf("получили статус %d, ожидали %d", w.Code, tt.statusCode)
			}
		})
	}
}

func TestHandleRedirect(t *testing.T) {
	app := setupApp()
	original := "http://example.com"
	shortID, _ := app.shortener.Shorten(original)

	tests := []struct {
		name       string
		path       string
		statusCode int
	}{
		{"успешный редирект", "/" + shortID, http.StatusFound},
		{"несуществующий shortID", "/unknown", http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			w := httptest.NewRecorder()

			app.handleRedirect(w, req)

			if w.Code != tt.statusCode {
				t.Errorf("получили статус %d, ожидали %d", w.Code, tt.statusCode)
			}
		})
	}
}
