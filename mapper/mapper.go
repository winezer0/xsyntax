package mapper

import (
	"fmt"
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/logging"
	"github.com/winezer0/xutils/utils"
)

// MapBuilder 映射构建器，用于构建各种查找映射
type MapBuilder struct{}

// NewMapBuilder 创建新的映射构建器
func NewMapBuilder() *MapBuilder {
	return &MapBuilder{}
}

// BuildAllMaps 构建所有映射关系
func (mb *MapBuilder) BuildAllMaps(parsedInfosMap map[string]*symodels.ParsedInfo) *MappingResult {
	logging.Info("开始构建所有映射关系...")

	// 获取所有信息
	allGlobalMethods := GetAllGlobalMethods(parsedInfosMap)
	allClassMethods := GetAllClassMethods(parsedInfosMap)
	allClassInfos := GetAllClassInfos(parsedInfosMap)

	// 合并所有方法信息
	allMethods := append(allGlobalMethods, allClassMethods...)
	if len(allMethods) > 0 {
		seenByID := make(map[string]int, len(allMethods))
		seenBySignature := make(map[string]int, len(allMethods))
		var deduped []symodels.MethodInfo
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
		allMethods = deduped
	}

	// 构建映射
	mappingResult := &MappingResult{
		MethodNameToIDs:     mb.BuildMethodNameMethodIDsMap(allMethods),
		MethodIDToInfo:      mb.BuildMethodIDMethodInfoMap(allMethods),
		ClassIDToInfo:       mb.BuildClassIDClassInfoMap(allClassInfos),
		ClassNameToIDs:      mb.BuildClassNameClassIDsMap(allClassInfos),
		ClassNamespaceToIDs: mb.BuildClassNamespaceClassIDsMap(allClassInfos),
		FileToMethodIDs:     mb.BuildFileToMethodIDsMap(allMethods),
		CalleeToCallerIDs:   mb.BuildCalleeToCallerIDsMap(allMethods),
	}

	logging.Info("所有映射关系构建完成")
	return mappingResult
}
