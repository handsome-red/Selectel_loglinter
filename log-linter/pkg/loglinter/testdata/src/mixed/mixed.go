package mixed

import (
    "log/slog"
    "go.uber.org/zap"
)

func testMixed() {
    slog.Info("slog message") // want "найден вызов логгера: slog.Info"
    
    logger, _ := zap.NewProduction()
    defer logger.Sync()
    logger.Info("zap message") // want "найден вызов логгера: logger.Info"
}
