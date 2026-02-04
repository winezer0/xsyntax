package syntaxutils

import (
	"github.com/winezer0/xsyntax/symodels"
)

func FindMethodByLine(parsed *symodels.ParsedInfo, file string, line int) map[string]interface{} {
	if parsed == nil {
		return nil
	}
	match := func(m map[string]interface{}) bool {
		s, sOk := m[string(symodels.MethodStart)].(int)
		e, eOk := m[string(symodels.MethodEnd)].(int)
		if !sOk || !eOk {
			return false
		}
		if line < s || line > e {
			return false
		}
		if file == "" {
			return true
		}
		if f, ok := m[string(symodels.MethodFile)].(string); ok {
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
		if methods, ok := c[string(symodels.ClassMethods)].([]map[string]interface{}); ok {
			for _, m := range methods {
				if match(m) {
					return m
				}
			}
		}
	}
	return nil
}
