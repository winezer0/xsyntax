package mapper

import (
	"fmt"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/hashutils"
	"github.com/winezer0/xutils/logging"
	"github.com/winezer0/xutils/utils"
)

// GetAllGlobalMethods 获取解析结果中的所有全局方法信息
func GetAllGlobalMethods(parsedMap map[string]*symodels.ParsedInfo) []symodels.MethodInfo {
	var allMethodInfos []symodels.MethodInfo
	for _, parsedInfo := range parsedMap {
		if parsedInfo == nil || parsedInfo.MethodInfos == nil {
			continue
		}
		for _, methodInfo := range parsedInfo.MethodInfos {
			if methodInfo.File == "" {
				methodInfo.File = parsedInfo.File
			}
			if methodInfo.Name != "" && methodInfo.Start > 0 && parsedInfo.File != "" {
				methodInfo.UniqId = langutils.GenMethodID(parsedInfo.File, methodInfo.Name, methodInfo.Start)
			}
			allMethodInfos = append(allMethodInfos, methodInfo)
		}
	}
	logging.Infof("获取到 %d 个全局方法", len(allMethodInfos))
	return allMethodInfos
}

// GetAllClassMethods 获取解析结果中的所有类方法信息
func GetAllClassMethods(parsedMap map[string]*symodels.ParsedInfo) []symodels.MethodInfo {
	var allMethodInfos []symodels.MethodInfo
	for _, parsedInfo := range parsedMap {
		if parsedInfo == nil || parsedInfo.ClassInfos == nil {
			continue
		}
		normalizedPath := utils.NormalizeFilepath(parsedInfo.File)
		prefix := hashutils.GetStrHashShort(normalizedPath)
		for _, classInfo := range parsedInfo.ClassInfos {
			for _, methodInfo := range classInfo.Methods {
				if methodInfo.File == "" {
					methodInfo.File = parsedInfo.File
				}
				if methodInfo.Name != "" && methodInfo.Start > 0 && normalizedPath != "" {
					methodInfo.UniqId = prefix + "_" + fmt.Sprintf("method_%s_%d", methodInfo.Name, methodInfo.Start)
				}
				allMethodInfos = append(allMethodInfos, methodInfo)
			}
		}
	}
	logging.Infof("获取到 %d 个类方法", len(allMethodInfos))
	return allMethodInfos
}

// GetAllClassInfos 获取解析结果中的所有类信息
func GetAllClassInfos(parsedMap map[string]*symodels.ParsedInfo) []symodels.ClassInfo {
	var allClassInfos []symodels.ClassInfo
	for _, parsedInfo := range parsedMap {
		if parsedInfo.ClassInfos != nil {
			allClassInfos = append(allClassInfos, parsedInfo.ClassInfos...)
		}
	}
	logging.Infof("获取到 %d 个类信息", len(allClassInfos))
	return allClassInfos
}
