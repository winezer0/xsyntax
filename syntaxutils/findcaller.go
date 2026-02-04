package syntaxutils

import (
	"github.com/winezer0/xsyntax/mapper"
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/utils"
)

type CallerInfo struct {
	CallerID   string
	CallerName string
	File       string
	StartLine  int
	EndLine    int
	Content    string
}

func FindCaller(methodID string, parsedInfos map[string]*symodels.ParsedInfo) []CallerInfo {
	if methodID == "" || len(parsedInfos) == 0 {
		return nil
	}
	mr := mapper.NewMapBuilder().BuildAllMaps(parsedInfos)
	targetInfo, ok := mr.MethodIDToInfo[methodID]
	if !ok {
		return nil
	}
	targetName, _ := targetInfo[string(symodels.MethodName)].(string)
	var refs []CallerInfo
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
					content := utils.ReadFileByRange(file, s, e)
					ref := CallerInfo{CallerID: id, CallerName: name, File: file, StartLine: s, EndLine: e, Content: content}
					refs = append(refs, ref)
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
							content := utils.ReadFileByRange(file, s, e)
							ref := CallerInfo{CallerID: id, CallerName: name, File: file, StartLine: s, EndLine: e, Content: content}
							refs = append(refs, ref)
							break
						}
					}
				}
			}
		}
	}
	return refs
}
