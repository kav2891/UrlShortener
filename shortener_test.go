package main

import (
	"testing"
)

func TestURLShortener_Shorten(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{"валидный HTTP URL", "http://example.com", false},
		{"валидный HTTPS URL", "https://google.com/search?q=test", false},
		{"невалидный URL", "not-a-url", true},
		{"пустая строка", "", true},
		{"неподдерживаемая схема", "ftp://example.com", true},
	}

	shortener := NewURLShortener()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shortID, err := shortener.Shorten(tt.url)
			if (err != nil) != tt.wantErr {
				t.Errorf("ошибка = %v, ожидали ошибку = %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if len(shortID) < 6 {
					t.Errorf("короткий ID слишком короткий: %s", shortID)
				}
			}
		})
	}
}

func TestURLShortener_GetOriginal(t *testing.T) {
	shortener := NewURLShortener()
	originalURL := "https://example.com"

	shortID, err := shortener.Shorten(originalURL)
	if err != nil {
		t.Fatalf("не удалось создать shortID: %v", err)
	}

	tests := []struct {
		name      string
		shortID   string
		wantErr   bool
		wantValue string
	}{
		{"существующий shortID", shortID, false, originalURL},
		{"несуществующий shortID", "unknown", true, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			val, err := shortener.GetOriginal(tt.shortID)
			if (err != nil) != tt.wantErr {
				t.Errorf("ошибка = %v, ожидали ошибку = %v", err, tt.wantErr)
			}
			if val != tt.wantValue {
				t.Errorf("получили %v, ожидали %v", val, tt.wantValue)
			}
		})
	}
}

func TestIsValidURL(t *testing.T) {
	tests := []struct {
		input string
		valid bool
	}{
		{"http://example.com", true},
		{"https://example.com/path", true},
		{"ftp://example.com", false},
		{"invalid", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if isValidURL(tt.input) != tt.valid {
				t.Errorf("для %s ожидали %v", tt.input, tt.valid)
			}
		})
	}
}
