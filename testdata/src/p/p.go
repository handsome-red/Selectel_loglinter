package p

import (
	// "context"
	"log/slog"
)

func TestLogMessages() {
	// 1. Проверка регистра
	slog.Info("Starting server") // want `log message must begin with a lowercase letter`

	// 2. Проверка английского языка  
	slog.Info("запуск сервера") // want `log message must be in English`

	// 3. Проверка спецсимволов
	slog.Info("server started!🚀") // want `log message contains invalid special characters or emoji`

	// 4. Проверка чувствительных данных
	// password := "123"
	// slog.Info("user password: " + password) // wфant `log message contains potentially sensitive data`
}