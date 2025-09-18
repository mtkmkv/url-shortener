package storage

// Storage определяет интерфейс для хранилищ URL.
type Storage interface {
	Save(shortID, originalURL string) error
	Get(shortID string) (string, bool)
}
