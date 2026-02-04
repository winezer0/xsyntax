package syntaxutils

import (
	"github.com/winezer0/xsyntax/symodels"
)

func GetGlobalExecutableBlocks(parsed *symodels.ParsedInfo) []BlockInfo {
	if parsed == nil {
		return nil
	}
	var ranges [][2]int
	for _, m := range parsed.MethodInfos {
		s, _ := m[string(symodels.MethodStart)].(int)
		e, _ := m[string(symodels.MethodEnd)].(int)
		if s > 0 && e >= s {
			ranges = append(ranges, [2]int{s, e})
		}
	}
	for _, c := range parsed.ClassInfos {
		s, _ := c[string(symodels.ClassStart)].(int)
		e, _ := c[string(symodels.ClassEnd)].(int)
		if s > 0 && e >= s {
			ranges = append(ranges, [2]int{s, e})
		}
		if methods, ok := c[string(symodels.ClassMethods)].([]map[string]interface{}); ok {
			for _, m := range methods {
				s, _ := m[string(symodels.MethodStart)].(int)
				e, _ := m[string(symodels.MethodEnd)].(int)
				if s > 0 && e >= s {
					ranges = append(ranges, [2]int{s, e})
				}
			}
		}
	}
	if len(ranges) == 0 {
		return nil
	}
	// sort by start
	for i := 0; i < len(ranges); i++ {
		for j := i + 1; j < len(ranges); j++ {
			if ranges[j][0] < ranges[i][0] {
				ranges[i], ranges[j] = ranges[j], ranges[i]
			}
		}
	}
	var blocks []BlockInfo
	// derive file from first method/class if available
	file := ""
	for _, m := range parsed.MethodInfos {
		if f, ok := m[string(symodels.MethodFile)].(string); ok && f != "" {
			file = f
			break
		}
	}
	if file == "" {
		for _, c := range parsed.ClassInfos {
			if f, ok := c[string(symodels.MethodFile)].(string); ok && f != "" {
				file = f
				break
			}
		}
	}
	prevEnd := 0
	for _, r := range ranges {
		if r[0]-prevEnd > 1 {
			start := prevEnd + 1
			end := r[0] - 1
			if start <= end {
				blocks = append(blocks, BlockInfo{File: file, StartLine: start, EndLine: end})
			}
		}
		if r[1] > prevEnd {
			prevEnd = r[1]
		}
	}
	// trailing block: conservatively add next line after last range
	if prevEnd > 0 {
		blocks = append(blocks, BlockInfo{File: file, StartLine: prevEnd + 1, EndLine: prevEnd + 1})
	}
	// trim zero/negative ranges
	var filtered []BlockInfo
	for _, b := range blocks {
		if b.StartLine > 0 && b.EndLine >= b.StartLine {
			filtered = append(filtered, b)
		}
	}
	return filtered
}
