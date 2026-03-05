package loglinter_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
	"log-linter/pkg/loglinter"
)

func TestAnalyzer(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), loglinter.Analyzer, "simple", "slog_basic", "zap_basic")
}

func TestMixedLoggers(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), loglinter.Analyzer, "mixed")
}