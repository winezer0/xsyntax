package syntax

import "github.com/winezer0/xsyntax/internal/analysis"

func FindCaller(targetMethodID string, allParsedInfos map[string]*analysis.ParsedInfo) []CallerRef {
	if targetMethodID == "" || len(allParsedInfos) == 0 {
		return nil
	}
	mr := analysis.NewMapBuilder().BuildAllMaps(allParsedInfos)
	targetInfo, ok := mr.MethodIDToInfo[targetMethodID]
	if !ok {
		return nil
	}
	targetName, _ := targetInfo[string(analysis.MethodName)].(string)
	var refs []CallerRef
	for _, parsed := range allParsedInfos {
		// global methods
		for _, m := range parsed.MethodInfos {
			called, _ := m[string(analysis.MethodCalledMethods)].([]map[string]interface{})
			for _, cm := range called {
				cname, _ := cm[string(analysis.MethodName)].(string)
				if cname == targetName && targetName != "" {
					name, _ := m[string(analysis.MethodName)].(string)
					file, _ := m[string(analysis.MethodFile)].(string)
					s, _ := m[string(analysis.MethodStart)].(int)
					e, _ := m[string(analysis.MethodEnd)].(int)
					id, _ := m[string(analysis.MethodUniqID)].(string)
					refs = append(refs, CallerRef{CallerID: id, CallerName: name, File: file, StartLine: s, EndLine: e})
					break
				}
			}
		}
		// class methods
		for _, c := range parsed.ClassInfos {
			if methods, ok := c[string(analysis.ClassMethods)].([]map[string]interface{}); ok {
				for _, m := range methods {
					called, _ := m[string(analysis.MethodCalledMethods)].([]map[string]interface{})
					for _, cm := range called {
						cname, _ := cm[string(analysis.MethodName)].(string)
						if cname == targetName && targetName != "" {
							name, _ := m[string(analysis.MethodName)].(string)
							file, _ := m[string(analysis.MethodFile)].(string)
							s, _ := m[string(analysis.MethodStart)].(int)
							e, _ := m[string(analysis.MethodEnd)].(int)
							id, _ := m[string(analysis.MethodUniqID)].(string)
							refs = append(refs, CallerRef{CallerID: id, CallerName: name, File: file, StartLine: s, EndLine: e})
							break
						}
					}
				}
			}
		}
	}
	return refs
}
