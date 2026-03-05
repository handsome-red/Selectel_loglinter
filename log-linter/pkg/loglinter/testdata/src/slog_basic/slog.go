package slogbasic

import "log/slog"

func testSlog() {
	slog.Info("user login", 
		slog.String("user", "alice"))
	
	slog.LogAttrs(nil, slog.LevelInfo, "message",
		slog.Int("count", 42))
	}