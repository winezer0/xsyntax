package parse_asp

import (
	"regexp"

	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/symodels"
)

// ASPVBLanguageParser 经典ASP最小解析（VBScript 函数/调用）
// 中文注释：无可用grammar时的兜底解析
type ASPVBLanguageParser struct{}

var aspStrict = true

func NewASPVBLanguageParser() (*ASPVBLanguageParser, error) { return &ASPVBLanguageParser{}, nil }

func (p *ASPVBLanguageParser) GetLanguage() *treesitter.Language { return nil }

func (p *ASPVBLanguageParser) GetFileExtensions() []string { return []string{".asp"} }

func (p *ASPVBLanguageParser) ParseContent(path string, content []byte) (*symodels.ParsedInfo, error) {
	s := string(content)

	// 1. Extract Dependencies (Includes)
	deps := p.analyzeDependentInfos(content)
	deps["language"] = "VBScript"

	// 2. Extract Methods (Functions & Subs) with proper scope tracking
	// Original regex only captured start line, not end line, making scope detection impossible.
	// We need a better parser for VBScript blocks.
	// Assuming single pass regex for structure.
	methods := parseVBFunctionsAndScope(s)

	// 3. Extract Calls and Assign to Methods or Global
	if aspStrict {
		callsRe := regexp.MustCompile(`(?i)\b([A-Za-z_][A-Za-z0-9_]*)\s*\(`)
		lines := regexp.MustCompile("\r?\n").Split(s, -1)

		for li, line := range lines {
			lineNum := li + 1
			// Skip comments ' or REM
			// Simple check: if ' appears before any code
			trimmed := regexp.MustCompile(`^\s*`).ReplaceAllString(line, "")
			if len(trimmed) > 0 && (trimmed[0] == '\'' || (len(trimmed) >= 3 && trimmed[0:3] == "REM")) {
				continue
			}

			// Remove inline comments for matching
			// This is rough, as ' could be in string

			cm := callsRe.FindAllStringSubmatch(line, -1)
			for _, m := range cm {
				if len(m) >= 2 {
					name := m[1]
					// Filter out keywords that look like function calls (If, While, etc. followed by paren)
					if isVBKeyword(name) {
						continue
					}

					callInfo := map[string]interface{}{
						string(symodels.CallName):  name,
						string(symodels.CallStart): lineNum,
						string(symodels.CallEnd):   lineNum,
					}

					// Find which method contains this line
					assigned := false
					for _, method := range methods {
						start := method[string(symodels.MethodStart)].(int)
						end := method[string(symodels.MethodEnd)].(int)
						if lineNum >= start && lineNum <= end {
							existingCalls := method[string(symodels.MethodCalled)].([]map[string]interface{})
							method[string(symodels.MethodCalled)] = append(existingCalls, callInfo)
							assigned = true
							break // Assuming no nested functions in VBScript standard
						}
					}

					if !assigned {
						// Global call - we can add to a global list or a special GLOBAL_CODE method
						// For now, let's look for a GLOBAL_CODE method or create one?
						// But usually we just leave them or collect in GlobalCalls
						// Let's attach to a virtual GLOBAL_CODE method if we want to track them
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
		DependInfos:   deps,
	}
	return parsedInfo, nil
}
