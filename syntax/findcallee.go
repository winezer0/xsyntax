package syntax

import (
	"github.com/winezer0/xsyntax/symodels"
)

func GetCalleeMethodCodes(method string, parsed *symodels.ParsedInfo) []CodeSnippet {
	if parsed == nil || method == "" {
		return nil
	}
	// locate target method info
	var target map[string]interface{}
	for _, m := range parsed.MethodInfos {
		if id, ok := m[string(symodels.MethodUniqID)].(string); ok && id == method {
			target = m
			break
		}
	}
	if target == nil {
		for _, c := range parsed.ClassInfos {
			if methods, ok := c[string(symodels.ClassMethods)].([]map[string]interface{}); ok {
				for _, m := range methods {
					if id, ok := m[string(symodels.MethodUniqID)].(string); ok && id == method {
						target = m
						break
					}
				}
			}
		}
	}
	if target == nil {
		return nil
	}
	called, _ := target[string(symodels.MethodCalledMethods)].([]map[string]interface{})
	var snippets []CodeSnippet
	// naive resolution: match by name in global methods and class methods within the same parsed
	for _, cm := range called {
		cname, _ := cm[string(symodels.MethodName)].(string)
		if cname == "" {
			continue
		}
		// search global methods
		for _, info := range parsed.MethodInfos {
			if n, _ := info[string(symodels.MethodName)].(string); n == cname {
				mid, _ := info[string(symodels.MethodUniqID)].(string)
				file, _ := info[string(symodels.MethodFile)].(string)
				s, _ := info[string(symodels.MethodStart)].(int)
				e, _ := info[string(symodels.MethodEnd)].(int)
				content := ReadCodeByRange(file, s, e)
				snippets = append(snippets, CodeSnippet{MethodID: mid, MethodName: n, File: file, StartLine: s, EndLine: e, Content: content})
			}
		}
		// search class methods
		for _, cls := range parsed.ClassInfos {
			if methods, ok := cls[string(symodels.ClassMethods)].([]map[string]interface{}); ok {
				for _, info := range methods {
					if n, _ := info[string(symodels.MethodName)].(string); n == cname {
						mid, _ := info[string(symodels.MethodUniqID)].(string)
						file, _ := info[string(symodels.MethodFile)].(string)
						s, _ := info[string(symodels.MethodStart)].(int)
						e, _ := info[string(symodels.MethodEnd)].(int)
						content := ReadCodeByRange(file, s, e)
						snippets = append(snippets, CodeSnippet{MethodID: mid, MethodName: n, File: file, StartLine: s, EndLine: e, Content: content})
					}
				}
			}
		}
	}
	return snippets
}
