package simple

import (
    "log/slog"
)

func TestLogMessages() {
    // 1. Лог-сообщения должны начинаться со строчной буквы
    slog.Info("Starting server on port 8080")          // want `log messages must begin with a lowercase letter: "Starting server on port 8080"`
    slog.Error("Failed to connect to database")        // want `log messages must begin with a lowercase letter: "Failed to connect to database"`
    
    slog.Info("starting server on port 8080")
    slog.Error("failed to connect to database")

    // 2. Лог-сообщения должны быть только на английском языке
    slog.Info("запуск сервера")                        // want `The log message must be in English \(contains the character: 'з'\)`
    slog.Error("ошибка подключения к базе данных")      // want `The log message must be in English \(contains the character: 'о'\)`
    
    slog.Info("starting server")
    slog.Error("failed to connect to database")

    // 3. Лог-сообщения не должны содержать спецсимволы или эмодзи
    slog.Info("server started!🚀")                      // want `log message contains special character '!' \(U\+0021\) at position 14: "server started!🚀"`
    slog.Error("connection failed!!!")                  // want `log message contains special character '!' \(U\+0021\) at position 17: "connection failed!!!"`
    slog.Warn("warning: something went wrong...")       // want `log message contains special character ':' \(U\+003A\) at position 7: "warning: something went wrong..."`
    
    slog.Info("server started")
    slog.Error("connection failed")
    slog.Warn("something went wrong")

    // 4. Лог-сообщения не должны содержать потенциально чувствительные данные
    slog.Info("user password: secret123")              // want `log message may contain sensitive data \(found "password"\): "user password: secret123"`
    slog.Debug("api_key=abc123")                       // want `log message may contain sensitive data \(found "api_key"\): "api_key=abc123"`
    slog.Info("token: xyz789")                         // want `log message may contain sensitive data \(found "token"\): "token: xyz789"`
    
    // Правильные сообщения - не должны вызывать диагностик
    slog.Info("user authenticated successfully")
    slog.Debug("api request completed")
    slog.Info("token validated")
}