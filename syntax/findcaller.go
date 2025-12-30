package syntax

import (
	"github.com/winezer0/xsyntax/internal/analysis"
	"github.com/winezer0/xsyntax/models"
)

func FindCaller(targetMethodID string, allParsedInfos map[string]*models.ParsedInfo) []CallerRef {
	if targetMethodID == "" || len(allParsedInfos) == 0 {
		return nil
	}
	mr := analysis.NewMapBuilder().BuildAllMaps(allParsedInfos)
	targetInfo, ok := mr.MethodIDToInfo[targetMethodID]
	if !ok {
		return nil
	}
	targetName, _ := targetInfo[string(models.MethodName)].(string)
	var refs []CallerRef
	for _, parsed := range allParsedInfos {
		// global methods
		for _, m := range parsed.MethodInfos {
			called, _ := m[string(models.MethodCalledMethods)].([]map[string]interface{})
			for _, cm := range called {
				cname, _ := cm[string(models.MethodName)].(string)
				if cname == targetName && targetName != "" {
					name, _ := m[string(models.MethodName)].(string)
					file, _ := m[string(models.MethodFile)].(string)
					s, _ := m[string(models.MethodStart)].(int)
					e, _ := m[string(models.MethodEnd)].(int)
					id, _ := m[string(models.MethodUniqID)].(string)
					refs = append(refs, CallerRef{CallerID: id, CallerName: name, File: file, StartLine: s, EndLine: e})
					break
				}
			}
		}
		// class methods
		for _, c := range parsed.ClassInfos {
			if methods, ok := c[string(models.ClassMethods)].([]map[string]interface{}); ok {
				for _, m := range methods {
					called, _ := m[string(models.MethodCalledMethods)].([]map[string]interface{})
					for _, cm := range called {
						cname, _ := cm[string(models.MethodName)].(string)
						if cname == targetName && targetName != "" {
							name, _ := m[string(models.MethodName)].(string)
							file, _ := m[string(models.MethodFile)].(string)
							s, _ := m[string(models.MethodStart)].(int)
							e, _ := m[string(models.MethodEnd)].(int)
							id, _ := m[string(models.MethodUniqID)].(string)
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
