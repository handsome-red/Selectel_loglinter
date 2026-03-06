package slog_basic

import "log/slog"

func testSlog() {
    slog.Info("user login", 
        slog.String("user", "alice")) // want "find logger call: slog.Info"
    
    slog.LogAttrs(nil, slog.LevelInfo, "message",
        slog.Int("count", 42)) // want "find logger call: slog.LogAttrs"
}