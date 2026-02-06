package symodels

// ParserConfig 解析器配置
type ParserConfig struct {
	ProjectName string   // 项目名称
	ProjectPath string   // 项目路径
	CacheFile   string   // 缓存文件路径
	Workers     int      // 并发工作数
	Languages   []string // 语言白名单
	SkipDirs    []string // 跳过目录
}

func NewParserConfig(projectName, projectPath string, workers int, skipDirs, languages []string, cacheFile string) *ParserConfig {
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
	PHP        LangType = "php"        // PHP
	Java       LangType = "java"       // Java
	Go         LangType = "go"         // Go
	CSharp     LangType = "csharp"     // C#
	ASPX       LangType = "aspx"       // ASPX
	ASP        LangType = "asp"        // ASP
	JavaScript LangType = "javascript" // JavaScript
	TypeScript LangType = "typescript" // TypeScript
	Python     LangType = "python"     // Python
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
