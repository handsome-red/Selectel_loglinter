package loglinter

import (
	"fmt"
	"go/ast"
	// "go/types"

	// "strings"

	"golang.org/x/tools/go/analysis"
)

const AnalyzerName = "loglinter"

var Analyzer = &analysis.Analyzer{
	Name: AnalyzerName,
	Doc: "check that logs are written correctly",
	Run: run,
}

func run(pass *analysis.Pass) (any, error)	{
	for _, file := range pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			callExpr, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}

			if !isLogFunction(callExpr, pass) {
				return true
			}

			checkLogCall(callExpr, pass)
			fmt.Println(isLogFunction(callExpr, pass))

			return true
		})
	}
	return nil, nil
}

func isLogFunction(call *ast.CallExpr, pass *analysis.Pass) bool {
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}

    obj := pass.TypesInfo.ObjectOf(selector.Sel)
    if obj == nil {
        return false
    }

	pkg := obj.Pkg()
	if pkg == nil {
		return false
	}

	return pkg.Path() == "log/slog" || pkg.Path() == "go.uber.org/zap"
}

func checkLogCall(call *ast.CallExpr, pass *analysis.Pass) {
	selector, _ := call.Fun.(*ast.SelectorExpr)

	pass.Reportf(call.Pos(), "find logger call: %s.%s", selector.X, selector.Sel.Name)
}