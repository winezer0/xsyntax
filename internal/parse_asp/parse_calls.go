package parse_asp

import (
	"fmt"
	"github.com/winezer0/xsyntax/symodels"
	"regexp"
	"strings"
)

// parseVBCalls 解析调用并分配给方法或全局
func parseVBCalls(text string, methods []symodels.MethodInfo) ([]symodels.MethodInfo, []symodels.CalleeInfo) {
	memberCallRe := regexp.MustCompile(`(?i)\b([A-Za-z_][A-Za-z0-9_]*)\s*\.\s*([A-Za-z_][A-Za-z0-9_]*)\s*\(`)
	callsRe := regexp.MustCompile(`(?i)\b([A-Za-z_][A-Za-z0-9_]*)\s*\(`)
	callStmtRe := regexp.MustCompile(`(?i)^\s*Call\s+([A-Za-z_][A-Za-z0-9_]*)(?:\s*\.\s*([A-Za-z_][A-Za-z0-9_]*))?(?:\s*\(([^)]*)\))?`)
	defRe := regexp.MustCompile(`(?i)^\s*(Public\s+|Private\s+)?(Function|Sub)\s+([A-Za-z_][A-Za-z0-9_]*)\b`)
	propRe := regexp.MustCompile(`(?i)^\s*(Public\s+|Private\s+)?Property\s+(Get|Let|Set)\s+([A-Za-z_][A-Za-z0-9_]*)\b`)
	lines := regexp.MustCompile("\r?\n").Split(text, -1)

	var globalCalls []symodels.CalleeInfo

	for li, line := range lines {
		lineNum := li + 1
		trimmed := regexp.MustCompile(`^\s*`).ReplaceAllString(line, "")
		if len(trimmed) > 0 && (trimmed[0] == '\'' || (len(trimmed) >= 3 && strings.ToUpper(trimmed[0:3]) == "REM")) {
			continue
		}
		if defRe.MatchString(line) || propRe.MatchString(line) {
			continue
		}
		lineSeen := make(map[string]bool)
		memberCallNames := make(map[string]bool)
		addCall := func(callInfo symodels.CalleeInfo) {
			key := fmt.Sprintf("%s|%s|%d", callInfo.Name, callInfo.Receiver, callInfo.StartLine)
			if lineSeen[key] {
				return
			}
			lineSeen[key] = true
			methods, globalCalls = appendCall(methods, globalCalls, callInfo)
		}

		if m := callStmtRe.FindStringSubmatch(line); len(m) >= 2 {
			name := m[1]
			receiver := ""
			if len(m) >= 3 && m[2] != "" {
				receiver = name
				name = m[2]
				memberCallNames[name] = true
			}
			if !isVBKeyword(name) {
				callInfo := symodels.CalleeInfo{
					Name:      name,
					Receiver:  receiver,
					StartLine: lineNum,
					EndLine:   lineNum,
				}
				addCall(callInfo)
			}
			continue
		}

		memberCalls := memberCallRe.FindAllStringSubmatch(line, -1)
		for _, m := range memberCalls {
			if len(m) >= 3 {
				receiver := m[1]
				name := m[2]
				if isVBKeyword(name) {
					continue
				}
				memberCallNames[name] = true
				callInfo := symodels.CalleeInfo{
					Name:      name,
					Receiver:  receiver,
					StartLine: lineNum,
					EndLine:   lineNum,
				}
				addCall(callInfo)
			}
		}

		cm := callsRe.FindAllStringSubmatch(line, -1)
		for _, m := range cm {
			if len(m) >= 2 {
				name := m[1]
				if isVBKeyword(name) {
					continue
				}
				if memberCallNames[name] {
					continue
				}
				callInfo := symodels.CalleeInfo{
					Name:      name,
					StartLine: lineNum,
					EndLine:   lineNum,
				}
				addCall(callInfo)
			}
		}
	}
	return methods, globalCalls
}

// appendCall 将调用归属到方法或全局
func appendCall(methods []symodels.MethodInfo, globalCalls []symodels.CalleeInfo, callInfo symodels.CalleeInfo) ([]symodels.MethodInfo, []symodels.CalleeInfo) {
	for i := range methods {
		start := methods[i].Start
		end := methods[i].End
		if callInfo.StartLine >= start && callInfo.StartLine <= end {
			methods[i].CalledMethods = append(methods[i].CalledMethods, callInfo)
			return methods, globalCalls
		}
	}
	globalCalls = append(globalCalls, callInfo)
	return methods, globalCalls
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
