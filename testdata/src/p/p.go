package p

import (
	"context"
	"log/slog"
	// "go.uber.org/zap"
)

func TestLogMessages() {
	// 1. Лог-сообщения должны начинаться со строчной буквы
	// slog (❌ неправильно)
	slog.Info("Starting server on port 8080")          // want `log messages must begin with a lowercase letter: "Starting server on port 8080"`
	slog.Error("Failed to connect to database")        // want `log messages must begin with a lowercase letter: "Failed to connect to database"`
	slog.InfoContext(context.Background(), "Server stopped") // want `log messages must begin with a lowercase letter: "Server stopped"`
	
	// slog (✅ правильно)
	slog.Info("starting server on port 8080")
	slog.Error("failed to connect to database")
	slog.InfoContext(context.Background(), "server stopped")
	
	// zap (❌ неправильно)
	// zap.L().Info("Starting server on port 8080")       // want `log messages must begin with a lowercase letter: "Starting server on port 8080"`
	// zap.L().Error("Failed to connect to database")     // want `log messages must begin with a lowercase letter: "Failed to connect to database"`
	
	// // zap (✅ правильно)
	// zap.L().Info("starting server on port 8080")
	// zap.L().Error("failed to connect to database")

	// 2. Лог-сообщения должны быть только на английском языке
	// slog (❌ неправильно)
	slog.Info("запуск сервера")                         // want `The log message must be in English \(contains the character: 'з' at position 0\)`
	slog.Error("ошибка подключения к базе данных")       // want `The log message must be in English \(contains the character: 'о' at position 0\)`
	
	// slog (✅ правильно)
	slog.Info("starting server")
	slog.Error("failed to connect to database")
	
	// zap (❌ неправильно)
	// zap.L().Info("запуск сервера")                      // want `The log message must be in English \(contains the character: 'з' at position 0\)`
	// zap.L().Error("ошибка подключения к базе данных")    // want `The log message must be in English \(contains the character: 'о' at position 0\)`
	
	// // zap (✅ правильно)
	// zap.L().Info("starting server")
	// zap.L().Error("failed to connect to database")

	// 3. Лог-сообщения не должны содержать спецсимволы или эмодзи
	// slog (❌ неправильно)
	slog.Info("server started!🚀")                      // want `log message contains special character '!' \(U\+0021\) at position 14: "server started!🚀"`
	slog.Error("connection failed!!!")                  // want `log message contains special character '!' \(U\+0021\) at position 17: "connection failed!!!"`
	slog.Warn("warning: something went wrong...")       // want `log message contains special character ':' \(U\+003A\) at position 8: "warning: something went wrong..."`
	
	// slog (✅ правильно)
	slog.Info("server started")
	slog.Error("connection failed")
	slog.Warn("something went wrong")
	
	// zap (❌ неправильно)
	// zap.L().Info("server started!🚀")                   // want `log message contains special character '!' \(U\+0021\) at position 14: "server started!🚀"`
	// zap.L().Error("connection failed!!!")               // want `log message contains special character '!' \(U\+0021\) at position 17: "connection failed!!!"`
	// zap.L().Warn("warning: something went wrong...")    // want `log message contains special character ':' \(U\+003A\) at position 8: "warning: something went wrong..."`
	
	// // zap (✅ правильно)
	// zap.L().Info("server started")
	// zap.L().Error("connection failed")
	// zap.L().Warn("something went wrong")

	// 4. Лог-сообщения не должны содержать потенциально чувствительные данные
	// slog (❌ неправильно - конкатенация с переменной)
	password := "secret123"
	slog.Info("user password: " + password)            // want `log message may contain sensitive data \(found "password"\): .*`
	
	apiKey := "abc123"
	slog.Debug("api_key=" + apiKey)                    // want `log message may contain sensitive data \(found "api_key"\): .*`
	
	token := "xyz789"
	slog.Info("token: " + token)                       // want `log message may contain sensitive data \(found "token"\): .*`
	
	// slog (❌ неправильно - строковый литерал с паролем)
	slog.Info("user password: 12345")                  // want `log message may contain sensitive data \(found "password"\): "user password: 12345"`
	
	// slog (✅ правильно)
	slog.Info("user authenticated successfully")
	slog.Debug("api request completed")
	slog.Info("token validated")
	
	// zap (❌ неправильно - конкатенация с переменной)
	// zapPassword := "secret123"
	// zap.L().Info("user password: " + zapPassword)      // want `log message may contain sensitive data \(found "password"\): .*`
	
	// zapApiKey := "abc123"
	// zap.L().Debug("api_key=" + zapApiKey)              // want `log message may contain sensitive data \(found "api_key"\): .*`
	
	// zapToken := "xyz789"
	// zap.L().Info("token: " + zapToken)                 // want `log message may contain sensitive data \(found "token"\): .*`
	
	// // zap (✅ правильно)
	// zap.L().Info("user authenticated successfully")
	// zap.L().Debug("api request completed")
	// zap.L().Info("token validated")
}