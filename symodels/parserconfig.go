package symodels

import (
	"fmt"
	"github.com/winezer0/xutils/hashutils"
)

// ParserConfig 解析器配置
type ParserConfig struct {
	ProjectName string
	ProjectPath string
	CacheFile   string
	Workers     int
	Languages   []string
	SkipDirs    []string
}

func NewParserConfig(projectName, projectPath, cacheFile string, workers int, skipDirs []string, languages []string) *ParserConfig {
	if len(cacheFile) == 0 {
		cacheFile = fmt.Sprintf("%s.%s.xsyntax.cache", projectName, hashutils.GetStrHashShort(projectPath))
	}

	return &ParserConfig{
		ProjectName: projectName,
		ProjectPath: projectPath,
		Workers:     workers,
		SkipDirs:    skipDirs,
		Languages:   languages,
		CacheFile:   cacheFile,
	}
}

// LangType 支持的编程语言类型（统一枚举）
type LangType string

const (
	PHP        LangType = "php"
	Java       LangType = "java"
	Go         LangType = "go"
	CSharp     LangType = "csharp"
	ASPX       LangType = "aspx"
	ASP        LangType = "asp"
	JavaScript LangType = "javascript"
	TypeScript LangType = "typescript"
	Python     LangType = "python"
)

func ParseLangType(s string) LangType {
	switch s {
	case string(PHP):
		return PHP
	case string(Java):
		return Java
	case string(Go):
		return Go
	case string(CSharp):
		return CSharp
	case string(ASPX):
		return ASPX
	case string(ASP):
		return ASP
	case string(JavaScript):
		return JavaScript
	case string(TypeScript):
		return TypeScript
	case string(Python):
		return Python
	default:
		return ""
	}
}
