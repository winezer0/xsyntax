package parse_asp

import (
	"github.com/winezer0/xsyntax/symodels"
	"regexp"
	"strings"
)

// parseVBVariables 解析变量 (Dim, Const, Public, Private)
// 注意：这会捕获所有变量，后续需根据作用域过滤
func parseVBVariables(text string) []symodels.VariableInfo {
	var res []symodels.VariableInfo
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

				info := symodels.VariableInfo{
					Name:      name,
					Start:     lineNum,
					End:       lineNum,
					ValueType: "variant",
					Modifiers: []string{modifier},
				}
				if modifier == "public" {
					info.IsPublic = true
				}
				if modifier == "const" {
					info.Category = string(symodels.VarCategoryConstant)
				}
				res = append(res, info)
			}
		}
	}
	return res
}
