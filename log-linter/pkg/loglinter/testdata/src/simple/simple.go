package simple

import "log/slog"

func test() {
	slog.Info("hello")
	slog.Debug("world")
	println("not a logger")
}