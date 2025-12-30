package syntax

import (
	"github.com/winezer0/xsyntax/models"
)

func FindMethodByLine(parsed *models.ParsedInfo, file string, line int) map[string]interface{} {
	if parsed == nil {
		return nil
	}
	match := func(m map[string]interface{}) bool {
		s, sOk := m[string(models.MethodStart)].(int)
		e, eOk := m[string(models.MethodEnd)].(int)
		if !sOk || !eOk {
			return false
		}
		if line < s || line > e {
			return false
		}
		if file == "" {
			return true
		}
		if f, ok := m[string(models.MethodFile)].(string); ok {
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
		if methods, ok := c[string(models.ClassMethods)].([]map[string]interface{}); ok {
			for _, m := range methods {
				if match(m) {
					return m
				}
			}
		}
	}
	return nil
}
