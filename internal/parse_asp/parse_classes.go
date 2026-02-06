package parse_asp

import (
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
	"regexp"
)

// parseVBClasses 解析 VBScript 类
func parseVBClasses(text string, path string) []symodels.ClassInfo {
	var res []symodels.ClassInfo
	lines := regexp.MustCompile("\r?\n").Split(text, -1)

	type pendingClass struct {
		Name  string
		Start int
		Info  symodels.ClassInfo
	}
	var current *pendingClass

	reStart := regexp.MustCompile(`(?i)^\s*Class\s+([A-Za-z_][A-Za-z0-9_]*)`)
	reEnd := regexp.MustCompile(`(?i)^\s*End\s+Class`)

	for i, line := range lines {
		lineNum := i + 1

		if current != nil {
			if reEnd.MatchString(line) {
				current.Info.End = lineNum
				res = append(res, current.Info)
				current = nil
				continue
			}
		}

		if current == nil {
			if m := reStart.FindStringSubmatch(line); len(m) >= 2 {
				info := symodels.ClassInfo{
					Name:    m[1],
					Start:   lineNum,
					End:     lineNum,
					Methods: []symodels.MethodInfo{},
				}
				info.UniqID = langutils.GenClassID(path, info.Name, info.Start)

				current = &pendingClass{
					Name:  m[1],
					Start: lineNum,
					Info:  info,
				}
			}
		}
	}

	if current != nil {
		current.Info.End = len(lines)
		res = append(res, current.Info)
	}

	return res
}
