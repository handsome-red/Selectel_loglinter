package zap_basic

import "go.uber.org/zap"

func testZap() {
	logger, _ := zap.NewProduction()
	defer logger.Sync()
	
	logger.Info("zap message", 
		zap.String("key", "value")) // want ""find logger call:: slog.Info"
	
	sugar := logger.Sugar()
	sugar.Infof("formatted %s", "string") // want ""find logger call:: slog.Info"
}