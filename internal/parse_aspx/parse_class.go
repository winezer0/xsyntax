package parse_aspx

import (
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

func offsetClassInfo(info symodels.ClassInfo, offset int, headerLines int, path string) symodels.ClassInfo {
	info.Start = applyLineOffset(info.Start, offset)
	info.End = applyLineOffset(info.End, offset)
	for i := range info.Properties {
		info.Properties[i].StartLine = applyLineOffset(info.Properties[i].StartLine, offset)
		info.Properties[i].EndLine = applyLineOffset(info.Properties[i].EndLine, offset)
	}
	for i := range info.Methods {
		info.Methods[i] = offsetMethodInfo(info.Methods[i], offset, headerLines)
		info.Methods[i].UniqId = langutils.GenMethodID(path, info.Methods[i].Name, info.Methods[i].Start)
	}
	return info
}

func mergeClassInfos(dst []symodels.ClassInfo, src []symodels.ClassInfo) []symodels.ClassInfo {
	index := make(map[string]int)
	for i, c := range dst {
		index[c.Name] = i
	}
	for _, c := range src {
		if c.Name == "" {
			continue
		}
		if i, ok := index[c.Name]; ok {
			if c.Start > 0 && (dst[i].Start == 0 || c.Start < dst[i].Start) {
				dst[i].Start = c.Start
			}
			if c.End > 0 && c.End > dst[i].End {
				dst[i].End = c.End
			}
			dst[i].Properties = append(dst[i].Properties, c.Properties...)
			dst[i].Methods = appendDedupMethods(dst[i].Methods, c.Methods)
		} else {
			dst = append(dst, c)
			index[c.Name] = len(dst) - 1
		}
	}
	return dst
}
