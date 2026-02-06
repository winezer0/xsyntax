package parse_asp

import (
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
	"regexp"
	"strings"
)

func parseVBFunctionsAndScope(text, path string) []symodels.MethodInfo {
	var res []symodels.MethodInfo
	lines := regexp.MustCompile("\r?\n").Split(text, -1)

	type pendingMethod struct {
		Name  string
		Type  string // function or sub
		Start int
		Info  symodels.MethodInfo
	}
	var current *pendingMethod

	// Regex for start，支持参数列表可选捕获
	reStart := regexp.MustCompile(`(?i)^\s*(Public\s+|Private\s+)?(Function|Sub)\s+([A-Za-z_][A-Za-z0-9_]*)\s*(\(([^)]*)\))?`)
	rePropStart := regexp.MustCompile(`(?i)^\s*(Public\s+|Private\s+)?Property\s+(Get|Let|Set)\s+([A-Za-z_][A-Za-z0-9_]*)\s*(\(([^)]*)\))?`)
	// Regex for end
	reEnd := regexp.MustCompile(`(?i)^\s*End\s+(Function|Sub)`)
	rePropEnd := regexp.MustCompile(`(?i)^\s*End\s+Property`)
	reByRef := regexp.MustCompile(`(?i)\b(ByRef|ByVal)\b`)

	for i, line := range lines {
		lineNum := i + 1

		// Check for end first if we are inside
		if current != nil {
			if strings.HasPrefix(current.Type, "property_") {
				if rePropEnd.MatchString(line) {
					current.Info.End = lineNum
					res = append(res, current.Info)
					current = nil
					continue
				}
			} else if m := reEnd.FindStringSubmatch(line); len(m) >= 2 {
				if (current.Type == "function" && strings.EqualFold(m[1], "Function")) ||
					(current.Type == "sub" && strings.EqualFold(m[1], "Sub")) {
					current.Info.End = lineNum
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

				info := symodels.MethodInfo{
					Name:          m[3],
					Start:         lineNum,
					End:           lineNum,
					MethodType:    methodType,
					CalledMethods: []symodels.CalleeInfo{},
				}
				// 解析参数 m[5] 是括号内的内容（如果存在）
				if len(m) >= 6 {
					params := parseVBParams(strings.TrimSpace(m[5]), reByRef)
					if len(params) > 0 {
						info.Params = params
					}
				}
				info.UniqId = langutils.GenMethodID(path, info.Name, info.Start)
				current = &pendingMethod{
					Name:  m[3],
					Type:  methodType,
					Start: lineNum,
					Info:  info,
				}
				continue
			}
			if m := rePropStart.FindStringSubmatch(line); len(m) >= 4 {
				propKind := strings.ToLower(m[2])
				methodType := "property_" + propKind
				info := symodels.MethodInfo{
					Name:          m[3],
					Start:         lineNum,
					End:           lineNum,
					MethodType:    methodType,
					CalledMethods: []symodels.CalleeInfo{},
				}
				if len(m) >= 6 {
					params := parseVBParams(strings.TrimSpace(m[5]), reByRef)
					if len(params) > 0 {
						info.Params = params
					}
				}
				info.UniqId = langutils.GenMethodID(path, info.Name, info.Start)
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
		current.Info.End = len(lines)
		res = append(res, current.Info)
	}

	return res
}
