package loglinter_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
	"log-linter/pkg/loglinter"
)

func TestAnalyzer(t *testing.T) {
	testdata := analysistest.TestData()

	testPackeges := []string{
		"simple",
		// "slog_basic",
		// "zap_basic",
		// "mixed",
	}
	
	analysistest.Run(t, testdata, loglinter.Analyzer, testPackeges...)
}