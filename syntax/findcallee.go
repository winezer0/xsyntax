package syntax

import "github.com/winezer0/xsyntax/internal/analysis"

func GetCalleeMethodCodes(method string, parsed *analysis.ParsedInfo) []CodeSnippet {
	if parsed == nil || method == "" {
		return nil
	}
	// locate target method info
	var target map[string]interface{}
	for _, m := range parsed.MethodInfos {
		if id, ok := m[string(analysis.MethodUniqID)].(string); ok && id == method {
			target = m
			break
		}
	}
	if target == nil {
		for _, c := range parsed.ClassInfos {
			if methods, ok := c[string(analysis.ClassMethods)].([]map[string]interface{}); ok {
				for _, m := range methods {
					if id, ok := m[string(analysis.MethodUniqID)].(string); ok && id == method {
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
	called, _ := target[string(analysis.MethodCalledMethods)].([]map[string]interface{})
	var snippets []CodeSnippet
	// naive resolution: match by name in global methods and class methods within the same parsed
	for _, cm := range called {
		cname, _ := cm[string(analysis.MethodName)].(string)
		if cname == "" {
			continue
		}
		// search global methods
		for _, info := range parsed.MethodInfos {
			if n, _ := info[string(analysis.MethodName)].(string); n == cname {
				mid, _ := info[string(analysis.MethodUniqID)].(string)
				file, _ := info[string(analysis.MethodFile)].(string)
				s, _ := info[string(analysis.MethodStart)].(int)
				e, _ := info[string(analysis.MethodEnd)].(int)
				content := ReadCodeByRange(file, s, e)
				snippets = append(snippets, CodeSnippet{MethodID: mid, MethodName: n, File: file, StartLine: s, EndLine: e, Content: content})
			}
		}
		// search class methods
		for _, cls := range parsed.ClassInfos {
			if methods, ok := cls[string(analysis.ClassMethods)].([]map[string]interface{}); ok {
				for _, info := range methods {
					if n, _ := info[string(analysis.MethodName)].(string); n == cname {
						mid, _ := info[string(analysis.MethodUniqID)].(string)
						file, _ := info[string(analysis.MethodFile)].(string)
						s, _ := info[string(analysis.MethodStart)].(int)
						e, _ := info[string(analysis.MethodEnd)].(int)
						content := ReadCodeByRange(file, s, e)
						snippets = append(snippets, CodeSnippet{MethodID: mid, MethodName: n, File: file, StartLine: s, EndLine: e, Content: content})
					}
				}
			}
		}
	}
	return snippets
}
