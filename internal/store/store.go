package store

import (
	"errors"
	


	"math/rand"
	"sync"
	"time"
)

type URLData struct {
	OriginalURL string
	Clicks      int
}

type MemoryStore struct {
	mu   sync.RWMutex
	data map[string]*URLData
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		data: make(map[string]*URLData),
	}
}

func (s *MemoryStore) Save(longURL string) string {
	s.mu.Lock()
	defer s.mu.Unlock()

	shortCode := generateShortCode(6)

	s.data[shortCode] = &URLData{
		OriginalURL: longURL,
		Clicks:      0,
	}
	return shortCode
}

func (s *MemoryStore) Get(shortCode string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, exists := s.data[shortCode]
	if !exists {
		return "", errors.New("Short code not found")
	}
	data.Clicks++
	return data.OriginalURL, nil
}
func generateShortCode(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	rand.Seed(time.Now().UnixNano())
	shortCode := make([]byte, length)
	for i := range shortCode {
		shortCode[i] = charset[rand.Intn(len(charset))]
		
		
	}
	return string(shortCode)
}
