package parse_aspx

import (
	"github.com/winezer0/xsyntax/symodels"
	"strconv"
)

func appendDedupMethods(dst []symodels.MethodInfo, src []symodels.MethodInfo) []symodels.MethodInfo {
	seen := make(map[string]bool)
	for _, m := range dst {
		key := m.Name + ":" + strconv.Itoa(m.Start)
		seen[key] = true
	}
	for _, m := range src {
		key := m.Name + ":" + strconv.Itoa(m.Start)
		if !seen[key] {
			dst = append(dst, m)
			seen[key] = true
		}
	}
	return dst
}

func offsetMethodInfo(info symodels.MethodInfo, offset int, headerLines int) symodels.MethodInfo {
	info.Start = applyLineOffset(info.Start, offset)
	info.End = applyLineOffset(info.End, offset)
	if len(info.CalledMethods) > 0 {
		info.CalledMethods = cloneCallsWithOffset(info.CalledMethods, offset, headerLines)
	}
	return info
}
