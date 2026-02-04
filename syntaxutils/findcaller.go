package syntaxutils

import (
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

func FindCaller(targetMethodID string, parsedInfos map[string]*symodels.ParsedInfo) []CallerRef {
	if targetMethodID == "" || len(parsedInfos) == 0 {
		return nil
	}
	mr := langutils.NewMapBuilder().BuildAllMaps(parsedInfos)
	targetInfo, ok := mr.MethodIDToInfo[targetMethodID]
	if !ok {
		return nil
	}
	targetName, _ := targetInfo[string(symodels.MethodName)].(string)
	var refs []CallerRef
	for _, parsed := range parsedInfos {
		// global methods
		for _, m := range parsed.MethodInfos {
			called, _ := m[string(symodels.MethodCalledMethods)].([]map[string]interface{})
			for _, cm := range called {
				cname, _ := cm[string(symodels.MethodName)].(string)
				if cname == targetName && targetName != "" {
					name, _ := m[string(symodels.MethodName)].(string)
					file, _ := m[string(symodels.MethodFile)].(string)
					s, _ := m[string(symodels.MethodStart)].(int)
					e, _ := m[string(symodels.MethodEnd)].(int)
					id, _ := m[string(symodels.MethodUniqID)].(string)
					refs = append(refs, CallerRef{CallerID: id, CallerName: name, File: file, StartLine: s, EndLine: e})
					break
				}
			}
		}
		// class methods
		for _, c := range parsed.ClassInfos {
			if methods, ok := c[string(symodels.ClassMethods)].([]map[string]interface{}); ok {
				for _, m := range methods {
					called, _ := m[string(symodels.MethodCalledMethods)].([]map[string]interface{})
					for _, cm := range called {
						cname, _ := cm[string(symodels.MethodName)].(string)
						if cname == targetName && targetName != "" {
							name, _ := m[string(symodels.MethodName)].(string)
							file, _ := m[string(symodels.MethodFile)].(string)
							s, _ := m[string(symodels.MethodStart)].(int)
							e, _ := m[string(symodels.MethodEnd)].(int)
							id, _ := m[string(symodels.MethodUniqID)].(string)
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
