package parse_asp

import (
	"github.com/winezer0/xsyntax/internal/langutils"
	"regexp"

	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/symodels"
)

// ASPVBLanguageParser 经典ASP最小解析（VBScript 函数/调用）
// 中文注释：无可用grammar时的兜底解析
type ASPVBLanguageParser struct{}

var aspStrict bool = true

func NewASPVBLanguageParser() *ASPVBLanguageParser { return &ASPVBLanguageParser{} }

func (p *ASPVBLanguageParser) GetLanguage() *treesitter.Language { return nil }

func (p *ASPVBLanguageParser) GetFileExtensions() []string { return []string{".parse_asp"} }

func (p *ASPVBLanguageParser) ParseContent(path string, content []byte) (*symodels.ParsedInfo, error) {
	s := string(content)
	methods := parseVBFunctions(s)
	if aspStrict {
		// 严格模式下，尝试解析调用（简单基于正则的调用语句）
		callsRe := regexp.MustCompile(`(?i)\b([A-Za-z_][A-Za-z0-9_]*)\s*\(`)
		for i := range methods {
			info := methods[i]
			// 预置空调用列表
			info[string(symodels.MethodCalled)] = []map[string]interface{}{}
		}
		lines := regexp.MustCompile("\r?\n").Split(s, -1)
		for li, line := range lines {
			cm := callsRe.FindAllStringSubmatch(line, -1)
			for _, m := range cm {
				if len(m) >= 2 {
					name := m[1]
					// 将调用附加到最后一个方法（近似）
					if len(methods) > 0 {
						last := methods[len(methods)-1]
						arr, _ := last[string(symodels.MethodCalled)].([]map[string]interface{})
						arr = append(arr, map[string]interface{}{string(symodels.CallName): name, string(symodels.CallStart): li + 1, string(symodels.CallEnd): li + 1})
						last[string(symodels.MethodCalled)] = arr
					}
				}
			}
		}
	}
	parsedInfo := &symodels.ParsedInfo{
		File:          path,
		Lang:          symodels.ASP,
		MethodInfos:   methods,
		ClassInfos:    nil,
		VariableInfos: nil,
		DependInfos:   map[string]interface{}{"language": "VBScript"},
	}
	return parsedInfo, nil
}

func (p *ASPVBLanguageParser) AnalyzeMethodInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	return nil
}
func (p *ASPVBLanguageParser) AnalyzeClassInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	return nil
}
func (p *ASPVBLanguageParser) AnalyzeVariableInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	return nil
}
func (p *ASPVBLanguageParser) AnalyzeDependentInfos(root *treesitter.Node, src []byte) map[string]interface{} {
	return map[string]interface{}{}
}

// AnalyzeGlobalCodeCalls 分析全局代码调用 (ASP VB通常是全局的，已由ParseFile处理)
func (p *ASPVBLanguageParser) AnalyzeGlobalCodeCalls(rootNode *treesitter.Node, sourceCode []byte) map[string]interface{} {
	return nil
}

// parseVBFunctions 解析 Function/Sub 定义
func parseVBFunctions(text string) []map[string]interface{} {
	var res []map[string]interface{}
	re := regexp.MustCompile(`(?i)^(\s*)(Function|Sub)\s+([A-Za-z_][A-Za-z0-9_]*)`) // 中文注释：最简定义行
	lines := regexp.MustCompile("\r?\n").Split(text, -1)
	for i, line := range lines {
		m := re.FindStringSubmatch(line)
		if len(m) >= 4 {
			info := map[string]interface{}{string(symodels.MethodName): m[3], string(symodels.MethodStart): i + 1, string(symodels.MethodEnd): i + 1}
			info[string(symodels.MethodUniqID)] = langutils.GenerateMethodID(info)
			res = append(res, info)
		}
	}
	return res
}
