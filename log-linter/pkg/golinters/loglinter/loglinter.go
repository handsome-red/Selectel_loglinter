package loglinter

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"github.com/golangci/golangci-lint/pkg/lint/linter"
)

const linterName = "loglinter"

var Analyzer = &analysis.Analyzer{
	Name: linterName,
	Doc: "check that logs are written correctly",
	Run: run,
	Requires: []*analysis.Analyzer{inspect.Analyzer},
}

var sensitivePatterns = []string{
	"password", "passwd", "pwd",
	"token", "api_key", "apikey", "secret",
	"key", "auth", "credential",
	"certificate", "cert", "private_key",
	"access_key", "secret_key",
}

var slogMethods = map[string]bool{
    "Info": true, "Debug": true, "Warn": true, "Error": true,
    "InfoContext": true, "DebugContext": true, "WarnContext": true, "ErrorContext": true,
}

var zapMethods = map[string]bool{
    "Info": true, "Debug": true, "Warn": true, "Error": true,
    "DPanic": true, "Panic": true, "Fatal": true,
}


type LogCall struct {
    Call      *ast.CallExpr
    Pass      *analysis.Pass
    Logger    string
    FuncName  string
    Message   string
    MessagePos token.Pos
}

type Settings struct {
    Strict           bool     `mapstructure:"strict"`
    SensitivePatterns []string `mapstructure:"sensitive_patterns"`
    CheckEnglish     bool     `mapstructure:"check_english"`
    CheckSpecial     bool     `mapstructure:"check_special"`
    CheckLowercase   bool     `mapstructure:"check_lowercase"`
    AllowedSpecial   []string `mapstructure:"allowed_special_chars"`
}

func New(settings *Settings) *linter.Config {
    analyzer := &analysis.Analyzer{
        Name: linterName,
        Doc:  "check that logs are written correctly",
        Run:  run,
    }
    
    // Настройка анализатора из конфига
    if settings != nil {
        if len(settings.SensitivePatterns) > 0 {
            sensitivePatterns = settings.SensitivePatterns
        }
    }
    
    lnt := linter.NewLinter(linterName, analyzer.Doc, []*analysis.Analyzer{analyzer}, nil)
    
    // Создаем конфиг
    cfg := linter.NewConfig(lnt)
    
    // Настраиваем
    cfg = cfg.WithSince("v1.60.0")
    cfg = cfg.WithLoadForGoAnalysis() // вместо WithLoadMode
    
    return cfg
}

func run(pass *analysis.Pass) (any, error)	{
	inspect := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	nodeFilter := []ast.Node{
		(*ast.CallExpr)(nil),
	}

	inspect.Preorder(nodeFilter, func(n ast.Node) {
		call := n.(*ast.CallExpr)

		logCall := detectLogCall(call, pass)
        if logCall == nil {
            return
        }

        message, pos := getMessage(pass, logCall)
        if message == "" {
            return
        }

        logCall.Message = message
        logCall.MessagePos = pos
        
        checkLogMessage(pass, logCall)
	})

	return nil, nil
}

func getMessage(pass *analysis.Pass, logCall *LogCall) (string, token.Pos) {
	if len(logCall.Call.Args) == 0 {
		return "", token.NoPos
	}

	switch logCall.Logger {
	case "slog":
		if strings.HasSuffix(logCall.FuncName, "Context") {
			if len(logCall.Call.Args) >= 2 {
				return extractString(pass, logCall.Call.Args[1])
			}
		} else {
			return extractString(pass, logCall.Call.Args[0])
		}
	}

	return "", token.NoPos
}

func extractString(pass *analysis.Pass, expr ast.Expr) (string, token.Pos) {
	switch lit := expr.(type) {
	case *ast.BasicLit:
		if lit.Kind == token.STRING {
			str := strings.Trim(lit.Value, "\"")
			return str, lit.Pos()
		}
	case *ast.Ident:
        if obj, ok := pass.TypesInfo.Uses[lit]; ok {
            if constant, ok := obj.(*types.Const); ok {
                val := constant.Val().String()
                return strings.Trim(val, "\""), lit.Pos()
            }
        }
	}
	return "", token.NoPos
}

func detectLogCall(call *ast.CallExpr, pass *analysis.Pass) *LogCall {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil
	}

	funcObj, ok := pass.TypesInfo.Uses[sel.Sel]
	if !ok || funcObj.Pkg() == nil {
		return nil
	}

	pkgPath := funcObj.Pkg().Path()
	funcName := funcObj.Name()

	logCall := &LogCall{
		Call: call,
		Pass: pass,
		FuncName: funcName,
	}

	if pkgPath == "log/slog" || strings.HasSuffix(pkgPath, "/slog") {
        if slogMethods[funcName] {
            logCall.Logger = "slog"
            return logCall
        }
    }
    
    if strings.Contains(pkgPath, "go.uber.org/zap") {
        if zapMethods[funcName] {
            logCall.Logger = "zap"
            return logCall
        }
    }
    
    return nil
}

func checkLogMessage(pass *analysis.Pass, logCall *LogCall) {
    
	if logCall.Message == "" {
		return
	}
	
    if checkSensitiveData(pass, logCall) {
		return
	}

    if checkEnglishOnly(pass, logCall) {
		return
	}
	
    if checkSpecialChars(pass, logCall) {
		return
	}
    
	if checkLowerCase(pass, logCall) {
		return
	}
}

func checkSensitiveData(pass *analysis.Pass, logCall *LogCall) bool {
	msgLower := strings.ToLower(logCall.Message)

	for _, pattern := range sensitivePatterns {
		if strings.Contains(msgLower, strings.ToLower(pattern)) {
			pass.Reportf(logCall.MessagePos, "log message may contain sensitive data (found %q): %q", 
				pattern, logCall.Message)
			return true
		}
	}

	return false
}

func checkSpecialChars(pass *analysis.Pass, logCall *LogCall) bool {
    for i, char := range logCall.Message {
        if (char >= 'a' && char <= 'z') || 
           (char >= 'A' && char <= 'Z') || 
           (char >= '0' && char <= '9') || 
           char == ' ' || char == '.' {
            continue
        }
        
        pass.Reportf(logCall.MessagePos, 
            "log message contains special character %q (U+%04X) at position %d: %q",
            char, char, i, logCall.Message)
        return true
    }
    return false
}

func checkLowerCase(pass *analysis.Pass, logCall *LogCall) bool {
	str := strings.TrimSpace(logCall.Message)
	firstChar := []rune(str)[0]

	if unicode.IsLetter(firstChar) && !unicode.IsLower(firstChar) {
		pass.Reportf(logCall.MessagePos, "log messages must begin with a lowercase letter: %q", logCall.Message)
		return true
	}

	return false
}

func checkEnglishOnly(pass *analysis.Pass, logCall *LogCall) bool {
	for _, char := range logCall.Message {
		if unicode.IsLetter(char) && !unicode.Is(unicode.Latin, char) {
			pass.Reportf(logCall.MessagePos, "The log message must be in English (contains the character: %q)", char)
			return true
		}
	}

	return false
}