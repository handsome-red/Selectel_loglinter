package zapbasic

import "go.uber.org/zap"

func testZap() {
	logger, _ := zap.NewProduction()
	defer logger.Sync()
	
	logger.Info("zap message", 
		zap.String("key", "value"))
	
	sugar := logger.Sugar()
	sugar.Infof("formatted %s", "string")
}