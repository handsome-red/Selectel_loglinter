package analyzer

import (
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"gopkg.in/yaml.v3"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

const linterName = "loglinter"

var Analyzer = &analysis.Analyzer{
	Name:     linterName,
	Doc:      "check that logs are written correctly",
	Run:      run,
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

type Config struct {
	Strict           bool     `json:"strict" yaml:"strict"`
	CheckEnglish     bool     `json:"check_english" yaml:"check_english"`
	CheckSpecial     bool     `json:"check_special" yaml:"check_special"`
	CheckLowercase   bool     `json:"check_lowercase" yaml:"check_lowercase"`
	SensitivePatterns []string `json:"sensitive_patterns" yaml:"sensitive_patterns"`
}

var defaultConfig = Config{
	Strict:         false,
	CheckEnglish:   true,
	CheckSpecial:   true,
	CheckLowercase: true,
	SensitivePatterns: []string{
		"password", "passwd", "pwd", "token", "api_key", 
		"apikey", "secret", "key", "auth", "credential",
	},
}



type LogCall struct {
	Call       *ast.CallExpr
	Pass       *analysis.Pass
	Logger     string
	FuncName   string
	Message    string
	MessagePos token.Pos
}

func LoadConfig() (*Config, error) {
	dir, err := os.Getwd()
	if err != nil {
		return &defaultConfig, nil
	}

	for {
		configPath := filepath.Join(dir, ".loglinter.yaml")
		if _, err := os.Stat(configPath); err == nil {
			return parseConfig(configPath)
		}
		
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	return &defaultConfig, nil
}

func parseConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

func run(pass *analysis.Pass) (any, error) {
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
		Call:     call,
		Pass:     pass,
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
			pass.Reportf(logCall.MessagePos, "log message contains potentially sensitive data")
			return true
		}
	}

	return false
}

func checkSpecialChars(pass *analysis.Pass, logCall *LogCall) bool {
	for _, char := range logCall.Message {
		if (char >= 'a' && char <= 'z') ||
			(char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') ||
			char == ' ' || char == '.' {
			continue
		}

		pass.Reportf(logCall.MessagePos, "log message contains invalid special characters or emoji")
		return true
	}

	return false
}

func checkLowerCase(pass *analysis.Pass, logCall *LogCall) bool {
	str := strings.TrimSpace(logCall.Message)
	if str == "" {
		return false
	}
	
	firstChar := []rune(str)[0]
	if unicode.IsLetter(firstChar) && !unicode.IsLower(firstChar) {
		fixed := string(unicode.ToLower(firstChar)) + str[1:]
		
		pass.Report(analysis.Diagnostic{
			Pos:     logCall.MessagePos,
			Message: "log message must begin with a lowercase letter",
			SuggestedFixes: []analysis.SuggestedFix{
				{
					Message: "Convert first letter to lowercase",
					TextEdits: []analysis.TextEdit{
						{
							Pos:     logCall.MessagePos,
							End:     logCall.MessagePos + token.Pos(len(str)),
							NewText: []byte(fixed),
						},
					},
				},
			},
		})
		return true
	}
	return false
}

func checkEnglishOnly(pass *analysis.Pass, logCall *LogCall) bool {
	for _, char := range logCall.Message {
		if unicode.IsLetter(char) && !unicode.Is(unicode.Latin, char) {
			pass.Reportf(logCall.MessagePos, "log message must be in English")
			return true
		}
	}

	return false
}