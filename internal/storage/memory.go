package storage

import "sync"

// MemoryStorage — простая реализация хранилища на основе map.
type MemoryStorage struct {
	data map[string]string
	mu   sync.RWMutex
}

// NewMemoryStorage создает новое хранилище в памяти.
func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		data: make(map[string]string),
	}
}

// Save сохраняет оригинальный URL под коротким идентификатором.
func (m *MemoryStorage) Save(shortID, originalURL string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[shortID] = originalURL
	return nil
}

// Get возвращает оригинальный URL по короткому идентификатору.
func (m *MemoryStorage) Get(shortID string) (string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	url, exists := m.data[shortID]
	return url, exists
}
