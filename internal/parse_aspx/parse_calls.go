package parse_aspx

import (
	"github.com/winezer0/xsyntax/symodels"
	"strconv"
)

func mergeCalls(dst []symodels.CalleeInfo, src []symodels.CalleeInfo) []symodels.CalleeInfo {
	seen := make(map[string]bool)
	for _, c := range dst {
		key := c.Name + ":" + strconv.Itoa(c.StartLine) + ":" + strconv.Itoa(c.EndLine)
		seen[key] = true
	}
	for _, c := range src {
		key := c.Name + ":" + strconv.Itoa(c.StartLine) + ":" + strconv.Itoa(c.EndLine)
		if !seen[key] {
			dst = append(dst, c)
			seen[key] = true
		}
	}
	return dst
}

func cloneCallsWithOffset(calls []symodels.CalleeInfo, offset int, headerLines int) []symodels.CalleeInfo {
	if len(calls) == 0 {
		return []symodels.CalleeInfo{}
	}
	res := make([]symodels.CalleeInfo, len(calls))
	for i, c := range calls {
		c.RelativeStartLine = applyLineOffset(c.StartLine, -headerLines)
		c.RelativeEndLine = applyLineOffset(c.EndLine, -headerLines)
		c.AbsoluteStartLine = applyLineOffset(c.StartLine, offset)
		c.AbsoluteEndLine = applyLineOffset(c.EndLine, offset)
		c.StartLine = c.AbsoluteStartLine
		c.EndLine = c.AbsoluteEndLine
		res[i] = c
	}
	return res
}

func extractCallsFromParsed(parsed *symodels.ParsedInfo, offset int, headerLines int) []symodels.CalleeInfo {
	var calls []symodels.CalleeInfo
	for _, m := range parsed.MethodInfos {
		if len(m.CalledMethods) == 0 {
			continue
		}
		offsetCalls := cloneCallsWithOffset(m.CalledMethods, offset, headerLines)
		calls = append(calls, offsetCalls...)
	}
	for _, c := range parsed.ClassInfos {
		for _, m := range c.Methods {
			if len(m.CalledMethods) == 0 {
				continue
			}
			offsetCalls := cloneCallsWithOffset(m.CalledMethods, offset, headerLines)
			calls = append(calls, offsetCalls...)
		}
	}
	return calls
}
