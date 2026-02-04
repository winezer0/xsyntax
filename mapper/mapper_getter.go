package mapper

import (
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/logging"
)

// GetAllGlobalMethods 获取解析结果中的所有全局方法信息
func (mb *MapBuilder) GetAllGlobalMethods(parsedInfos map[string]*symodels.ParsedInfo) []map[string]interface{} {
	var allMethodInfos []map[string]interface{}

	for _, parsedInfo := range parsedInfos {
		if parsedInfo.MethodInfos != nil {
			allMethodInfos = append(allMethodInfos, parsedInfo.MethodInfos...)
		}
	}

	logging.Infof("获取到 %d 个全局方法", len(allMethodInfos))
	return allMethodInfos
}

// GetAllClassMethods 获取解析结果中的所有类方法信息
func (mb *MapBuilder) GetAllClassMethods(parsedInfos map[string]*symodels.ParsedInfo) []map[string]interface{} {
	var allMethodInfos []map[string]interface{}

	for _, parsedInfo := range parsedInfos {
		if parsedInfo.ClassInfos != nil {
			for _, classInfo := range parsedInfo.ClassInfos {
				if methods, ok := classInfo[string(symodels.ClassMethods)].([]map[string]interface{}); ok {
					allMethodInfos = append(allMethodInfos, methods...)
				}
			}
		}
	}

	logging.Infof("获取到 %d 个类方法", len(allMethodInfos))
	return allMethodInfos
}

// GetAllClassInfos 获取解析结果中的所有类信息
func (mb *MapBuilder) GetAllClassInfos(parsedInfos map[string]*symodels.ParsedInfo) []map[string]interface{} {
	var allClassInfos []map[string]interface{}

	for _, parsedInfo := range parsedInfos {
		if parsedInfo.ClassInfos != nil {
			allClassInfos = append(allClassInfos, parsedInfo.ClassInfos...)
		}
	}

	logging.Infof("获取到 %d 个类信息", len(allClassInfos))
	return allClassInfos
}
