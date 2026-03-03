package main

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/url"
	"strings"
	"sync"
)

type URLShortener struct {
	urls map[string]string
	mu   sync.RWMutex
}

func NewURLShortener() *URLShortener {
	return &URLShortener{
		urls: make(map[string]string),
	}
}

// Shorten создает короткий идентификатор для URL
func (us *URLShortener) Shorten(originalURL string) (string, error) {
	if !isValidURL(originalURL) {
		return "", errors.New("invalid URL")
	}

	var shortID string
	for {
		shortID = generateShortID()
		us.mu.RLock()
		_, exists := us.urls[shortID]
		us.mu.RUnlock()
		if !exists {
			break
		}
	}

	us.mu.Lock()
	us.urls[shortID] = originalURL
	us.mu.Unlock()

	return shortID, nil
}

// GetOriginal возвращает оригинальный URL по короткому ID
func (us *URLShortener) GetOriginal(shortID string) (string, error) {
	us.mu.RLock()
	defer us.mu.RUnlock()

	original, ok := us.urls[shortID]
	if !ok {
		return "", errors.New("short URL not found")
	}
	return original, nil
}

// generateShortID генерирует случайный короткий идентификатор (6-8 символов)
func generateShortID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return strings.TrimRight(base64.URLEncoding.EncodeToString(b), "=")[:8]
}

// isValidURL проверяет корректность URL
func isValidURL(str string) bool {
	if str == "" {
		return false
	}
	parsed, err := url.ParseRequestURI(str)
	if err != nil {
		return false
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return false
	}
	if parsed.Host == "" {
		return false
	}
	return true
}
