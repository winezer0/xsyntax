package mapper

import (
	"fmt"
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/utils"
)

// GetAllGlobalMethods 获取解析结果中的所有全局方法信息
func (m *Mapper) GetAllGlobalMethods() []symodels.MethodInfo {
	var allMethodInfos []symodels.MethodInfo
	for _, parsedInfo := range m.ParsedInfoMap {
		methodInfos := parsedInfo.GetMethodInfos()
		if len(methodInfos) > 0 {
			allMethodInfos = append(allMethodInfos, methodInfos...)
		}
	}
	return allMethodInfos
}

// GetAllClassMethods 获取解析结果中的所有类方法信息
func (m *Mapper) GetAllClassMethods() []symodels.MethodInfo {
	var allMethodInfos []symodels.MethodInfo
	for _, parsedInfo := range m.ParsedInfoMap {
		methodInfos := parsedInfo.GetClassesMethodInfos()
		if len(methodInfos) > 0 {
			allMethodInfos = append(allMethodInfos, methodInfos...)
		}
	}
	return allMethodInfos
}

// GetAllClassInfos 获取解析结果中的所有类信息
func (m *Mapper) GetAllClassInfos() []symodels.ClassInfo {
	var allClassInfos []symodels.ClassInfo
	for _, parsedInfo := range m.ParsedInfoMap {
		if parsedInfo.ClassInfos != nil {
			allClassInfos = append(allClassInfos, parsedInfo.ClassInfos...)
		}
	}
	return allClassInfos
}

// DedupMethodInfos 去重 MethodInfos
func DedupMethodInfos(allMethods []symodels.MethodInfo) []symodels.MethodInfo {
	if len(allMethods) == 0 {
		return []symodels.MethodInfo{}
	}

	var deduped []symodels.MethodInfo
	seenByID := make(map[string]int, len(allMethods))
	seenBySignature := make(map[string]int, len(allMethods))
	for _, methodInfo := range allMethods {
		index := -1
		if methodInfo.UniqId != "" {
			if existingIndex, exists := seenByID[methodInfo.UniqId]; exists {
				index = existingIndex
			}
		} else {
			normalizedPath := utils.NormalizeFilepath(methodInfo.File)
			signature := fmt.Sprintf("%s|%s|%d|%d|%s", normalizedPath, methodInfo.Name, methodInfo.Start, methodInfo.End, methodInfo.Class)
			if existingIndex, exists := seenBySignature[signature]; exists {
				index = existingIndex
			}
		}

		if index >= 0 {
			existing := deduped[index]
			if existing.UniqId == "" && methodInfo.UniqId != "" {
				existing.UniqId = methodInfo.UniqId
			}
			if existing.File == "" && methodInfo.File != "" {
				existing.File = methodInfo.File
			}
			if len(existing.CalledMethods) == 0 && len(methodInfo.CalledMethods) > 0 {
				existing.CalledMethods = methodInfo.CalledMethods
			}
			if existing.MethodType == "" && methodInfo.MethodType != "" {
				existing.MethodType = methodInfo.MethodType
			}
			deduped[index] = existing
			continue
		}

		if methodInfo.UniqId != "" {
			seenByID[methodInfo.UniqId] = len(deduped)
		} else {
			normalizedPath := utils.NormalizeFilepath(methodInfo.File)
			signature := fmt.Sprintf("%s|%s|%d|%d|%s", normalizedPath, methodInfo.Name, methodInfo.Start, methodInfo.End, methodInfo.Class)
			seenBySignature[signature] = len(deduped)
		}
		deduped = append(deduped, methodInfo)
	}
	return deduped
}
