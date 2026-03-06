package mixed

import (
    "log/slog"
    "go.uber.org/zap"
)

func testMixed() {
    slog.Info("slog message") // want ""find logger call:: slog.Info"
    
    logger, _ := zap.NewProduction()
    defer logger.Sync()
    logger.Info("zap message") // want ""find logger call:: logger.Info"
}
