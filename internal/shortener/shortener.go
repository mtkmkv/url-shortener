package shortener

import (
	"math/rand"
	"time"
)

const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func init() {
	// Инициализация генератора случайных чисел
	rand.Seed(time.Now().UnixNano())
}

// GenerateID генерирует случайный короткий идентификатор заданной длины.
func GenerateID(length int) string {
	b := make([]byte, length)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}
