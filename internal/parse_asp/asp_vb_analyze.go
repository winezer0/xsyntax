package parse_asp

import (
	"regexp"
	"strings"

	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

func (p *ASPVBLanguageParser) analyzeDependentInfos(src []byte) map[string]interface{} {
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
		info[string(symodels.DepsIncludes)] = includes
	}
	return info
}

// parseVBClasses 解析 VBScript 类
func parseVBClasses(text string) []map[string]interface{} {
	var res []map[string]interface{}
	lines := regexp.MustCompile("\r?\n").Split(text, -1)

	type pendingClass struct {
		Name  string
		Start int
		Info  map[string]interface{}
	}
	var current *pendingClass

	reStart := regexp.MustCompile(`(?i)^\s*Class\s+([A-Za-z_][A-Za-z0-9_]*)`)
	reEnd := regexp.MustCompile(`(?i)^\s*End\s+Class`)

	for i, line := range lines {
		lineNum := i + 1

		if current != nil {
			if reEnd.MatchString(line) {
				current.Info[string(symodels.ClassEnd)] = lineNum
				res = append(res, current.Info)
				current = nil
				continue
			}
		}

		if current == nil {
			if m := reStart.FindStringSubmatch(line); len(m) >= 2 {
				info := map[string]interface{}{
					string(symodels.ClassName):    m[1],
					string(symodels.ClassStart):   lineNum,
					string(symodels.ClassEnd):     lineNum,
					string(symodels.ClassMethods): []map[string]interface{}{},
				}
				// 简单的唯一ID生成
				info[string(symodels.ClassUniqID)] = m[1]

				current = &pendingClass{
					Name:  m[1],
					Start: lineNum,
					Info:  info,
				}
			}
		}
	}

	if current != nil {
		current.Info[string(symodels.ClassEnd)] = len(lines)
		res = append(res, current.Info)
	}

	return res
}

// parseVBVariables 解析变量 (Dim, Const, Public, Private)
// 注意：这会捕获所有变量，后续需根据作用域过滤
func parseVBVariables(text string) []map[string]interface{} {
	var res []map[string]interface{}
	lines := regexp.MustCompile("\r?\n").Split(text, -1)

	// Regex for: Dim x, y OR Const x = 1 OR Public x
	reVar := regexp.MustCompile(`(?i)^\s*(Dim|Public|Private|Const)\s+([A-Za-z0-9_,\s=]+)`)

	for i, line := range lines {
		lineNum := i + 1
		// Remove comments
		code := line
		if idx := strings.Index(code, "'"); idx >= 0 {
			code = code[:idx]
		}
		if len(strings.TrimSpace(code)) == 0 {
			continue
		}

		if m := reVar.FindStringSubmatch(code); len(m) >= 3 {
			modifier := strings.ToLower(m[1])
			varsPart := m[2]

			// Split by comma for multiple variables: Dim x, y
			parts := strings.Split(varsPart, ",")
			for _, part := range parts {
				part = strings.TrimSpace(part)
				if part == "" {
					continue
				}

				// Handle Const x = 1 or Dim x = 1 (illegal in VBS but handle assignment)
				// or Dim a(10)

				// Extract name
				nameEnd := len(part)
				// Stop at space, (, or =
				if idx := strings.IndexAny(part, " (="); idx >= 0 {
					nameEnd = idx
				}
				name := part[:nameEnd]

				if name == "" {
					continue
				}

				info := map[string]interface{}{
					string(symodels.VarName):      name,
					string(symodels.VarStart):     lineNum,
					string(symodels.VarEnd):       lineNum,
					string(symodels.VarType):      "variant", // Default VBScript type
					string(symodels.VarModifiers): modifier,
				}
				res = append(res, info)
			}
		}
	}
	return res
}

func parseVBFunctionsAndScope(text string) []map[string]interface{} {
	var res []map[string]interface{}
	lines := regexp.MustCompile("\r?\n").Split(text, -1)

	type pendingMethod struct {
		Name  string
		Type  string // function or sub
		Start int
		Info  map[string]interface{}
	}
	var current *pendingMethod

	// Regex for start，支持参数列表可选捕获
	reStart := regexp.MustCompile(`(?i)^\s*(Public\s+|Private\s+)?(Function|Sub)\s+([A-Za-z_][A-Za-z0-9_]*)\s*(\(([^)]*)\))?`)
	// Regex for end
	reEnd := regexp.MustCompile(`(?i)^\s*End\s+(Function|Sub)`)
	reByRef := regexp.MustCompile(`(?i)\b(ByRef|ByVal)\b`)

	for i, line := range lines {
		lineNum := i + 1

		// Check for end first if we are inside
		if current != nil {
			if m := reEnd.FindStringSubmatch(line); len(m) >= 2 {
				// Verify type matches (End Function vs End Sub)
				if (current.Type == "function" && strings.EqualFold(m[1], "Function")) ||
					(current.Type == "sub" && strings.EqualFold(m[1], "Sub")) {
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
				if strings.EqualFold(m[2], "Sub") {
					methodType = "sub"
				}

				info := map[string]interface{}{
					string(symodels.MethodName):          m[3],
					string(symodels.MethodStart):         lineNum,
					string(symodels.MethodEnd):           lineNum, // Default to 1 line if no End found
					string(symodels.MethodType):          methodType,
					string(symodels.MethodCalledMethods): []map[string]interface{}{},
				}
				// 解析参数 m[5] 是括号内的内容（如果存在）
				if len(m) >= 6 {
					paramText := strings.TrimSpace(m[5])
					if paramText != "" {
						parts := strings.Split(paramText, ",")
						var params []map[string]interface{}
						for idx, part := range parts {
							name := strings.TrimSpace(part)
							// 去掉类型声明或 ByRef/ByVal 关键字（简单处理）
							name = reByRef.ReplaceAllString(name, "")
							name = strings.TrimSpace(name)
							if name == "" {
								continue
							}
							// 去掉可能的 As Type 或默认值
							var pType string
							var pDefault string
							lname := name
							if p := strings.Index(strings.ToLower(lname), " as "); p >= 0 {
								typeStr := strings.TrimSpace(lname[p+4:])
								if ep := strings.Index(typeStr, "="); ep >= 0 {
									pDefault = strings.TrimSpace(typeStr[ep+1:])
									typeStr = strings.TrimSpace(typeStr[:ep])
								}
								pType = strings.TrimSpace(typeStr)
								lname = strings.TrimSpace(lname[:p])
							}
							if eq := strings.Index(lname, "="); eq >= 0 {
								pDefault = strings.TrimSpace(lname[eq+1:])
								lname = strings.TrimSpace(lname[:eq])
							}
							name = lname
							// 只保留标识符前缀
							if p := strings.IndexAny(name, "():"); p >= 0 {
								name = strings.TrimSpace(name[:p])
							}
							if name != "" {
								params = append(params, map[string]interface{}{
									string(symodels.ParamName):  name,
									string(symodels.ParamIndex): idx,
									string(symodels.ParamType):  pType,
									string(symodels.ParamDefault): pDefault,
								})
							}
						}
						if len(params) > 0 {
							info[string(symodels.MethodParams)] = params
						}
					}
				}
				info[string(symodels.MethodUniqID)] = langutils.GenerateMethodID(info)

				current = &pendingMethod{
					Name:  m[3],
					Type:  methodType,
					Start: lineNum,
					Info:  info,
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
		"Class": true, "Function": true, "Sub": true, "Property": true,
		"Public": true, "Private": true, "New": true, "Nothing": true,
	}
	return keywords[name]
}

// parseVBCalls 解析调用并分配给方法或全局
func parseVBCalls(s string, methods []map[string]interface{}) ([]map[string]interface{}, []map[string]interface{}) {
	callsRe := regexp.MustCompile(`(?i)\b([A-Za-z_][A-Za-z0-9_]*)\s*\(`)
	lines := regexp.MustCompile("\r?\n").Split(s, -1)

	var globalCalls []map[string]interface{}

	for li, line := range lines {
		lineNum := li + 1
		trimmed := regexp.MustCompile(`^\s*`).ReplaceAllString(line, "")
		if len(trimmed) > 0 && (trimmed[0] == '\'' || (len(trimmed) >= 3 && strings.ToUpper(trimmed[0:3]) == "REM")) {
			continue
		}

		cm := callsRe.FindAllStringSubmatch(line, -1)
		for _, m := range cm {
			if len(m) >= 2 {
				name := m[1]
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
						existingCalls := method[string(symodels.MethodCalledMethods)].([]map[string]interface{})
						method[string(symodels.MethodCalledMethods)] = append(existingCalls, callInfo)
						assigned = true
						break
					}
				}

				if !assigned {
					globalCalls = append(globalCalls, callInfo)
				}
			}
		}
	}
	return methods, globalCalls
}
