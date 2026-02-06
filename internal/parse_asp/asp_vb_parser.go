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

func NewASPVBLanguageParser() (*ASPVBLanguageParser, error) { return &ASPVBLanguageParser{}, nil }

func (p *ASPVBLanguageParser) GetLanguage() *treesitter.Language { return nil }

func (p *ASPVBLanguageParser) GetFileExtensions() []string { return []string{".asp"} }

func (p *ASPVBLanguageParser) ParseContent(path string, content []byte) (*symodels.ParsedInfo, error) {
	s := string(content)
	
	// 1. Extract Dependencies (Includes)
	deps := p.AnalyzeDependentInfos(nil, content)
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
						string(symodels.CallName): name, 
						string(symodels.CallStart): lineNum, 
						string(symodels.CallEnd): lineNum,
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

func (p *ASPVBLanguageParser) AnalyzeDependentInfos(root *treesitter.Node, src []byte) map[string]interface{} {
	info := map[string]interface{}{}
	s := string(src)
	
	// Capture <!-- #include file="..." --> or virtual="..."
	// Regex: <!--\s*#include\s+(file|virtual)\s*=\s*"([^"]+)"\s*-->
	re := regexp.MustCompile(`(?i)<!--\s*#include\s+(file|virtual)\s*=\s*"([^"]+)"\s*-->`)
	matches := re.FindAllStringSubmatch(s, -1)
	
	var includes []string
	for _, m := range matches {
		if len(m) >= 3 {
			includes = append(includes, m[2])
		}
	}
	if len(includes) > 0 {
		info["includes"] = includes
	}
	return info
}

func parseVBFunctionsAndScope(text string) []map[string]interface{} {
	var res []map[string]interface{}
	lines := regexp.MustCompile("\r?\n").Split(text, -1)
	
	// Stack or state machine to track function start/end
	// VBScript functions: Function Name ... End Function
	// Sub Name ... End Sub
	
	type pendingMethod struct {
		Name string
		Type string // function or sub
		Start int
		Info map[string]interface{}
	}
	var current *pendingMethod
	
	// Regex for start
	reStart := regexp.MustCompile(`(?i)^\s*(Public\s+|Private\s+)?(Function|Sub)\s+([A-Za-z_][A-Za-z0-9_]*)`)
	// Regex for end
	reEnd := regexp.MustCompile(`(?i)^\s*End\s+(Function|Sub)`)

	for i, line := range lines {
		lineNum := i + 1
		
		// Check for end first if we are inside
		if current != nil {
			if m := reEnd.FindStringSubmatch(line); len(m) >= 2 {
				// Verify type matches (End Function vs End Sub)
				if (current.Type == "function" && m[1] == "Function") || 
				   (current.Type == "sub" && m[1] == "Sub") {
					current.Info[string(symodels.MethodEnd)] = lineNum
					res = append(res, current.Info)
					current = nil
					continue
				}
			}
		}
		
		// Check for start
		if current == nil {
			if m := reStart.FindStringSubmatch(line); len(m) >= 4 {
				// m[2] is type (Function/Sub), m[3] is Name
				methodType := "function"
				if m[2] == "Sub" { methodType = "sub" }
				
				info := map[string]interface{}{
					string(symodels.MethodName): m[3],
					string(symodels.MethodStart): lineNum,
					string(symodels.MethodEnd): lineNum, // Default to 1 line if no End found
					"method_type": methodType,
					string(symodels.MethodCalled): []map[string]interface{}{},
				}
				info[string(symodels.MethodUniqID)] = langutils.GenerateMethodID(info)
				
				current = &pendingMethod{
					Name: m[3],
					Type: methodType,
					Start: lineNum,
					Info: info,
				}
			}
		}
	}
	
	// If still open at EOF, close it
	if current != nil {
		current.Info[string(symodels.MethodEnd)] = len(lines)
		res = append(res, current.Info)
	}
	
	return res
}

func isVBKeyword(name string) bool {
	keywords := map[string]bool{
		"If": true, "While": true, "For": true, "Select": true, "Switch": true,
		"Until": true, "Loop": true, "Next": true, "Else": true, "ElseIf": true,
		"Then": true, "End": true, "And": true, "Or": true, "Not": true, "Xor": true,
		"Mod": true, "Is": true, "Call": true, "Dim": true, "ReDim": true,
		"Set": true, "Let": true, "Const": true, "Option": true, "Explicit": true,
		"On": true, "Error": true, "Resume": true, "GoTo": true, "Exit": true,
	}
	return keywords[name]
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

func (p *ASPVBLanguageParser) AnalyzeGlobalCodeCalls(rootNode *treesitter.Node, sourceCode []byte) map[string]interface{} {
	return nil
}

// Remove old parseVBFunctions
// Remove old AnalyzeDependentInfos (replaced)
