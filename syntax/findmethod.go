package syntax

import "github.com/winezer0/xsyntax/internal/analysis"

func FindMethodByLine(parsed *analysis.ParsedInfo, file string, line int) map[string]interface{} {
	if parsed == nil {
		return nil
	}
	match := func(m map[string]interface{}) bool {
		s, sOk := m[string(analysis.MethodStart)].(int)
		e, eOk := m[string(analysis.MethodEnd)].(int)
		if !sOk || !eOk {
			return false
		}
		if line < s || line > e {
			return false
		}
		if file == "" {
			return true
		}
		if f, ok := m[string(analysis.MethodFile)].(string); ok {
			return f == file
		}
		return true
	}
	for _, m := range parsed.MethodInfos {
		if match(m) {
			return m
		}
	}
	for _, c := range parsed.ClassInfos {
		if methods, ok := c[string(analysis.ClassMethods)].([]map[string]interface{}); ok {
			for _, m := range methods {
				if match(m) {
					return m
				}
			}
		}
	}
	return nil
}
