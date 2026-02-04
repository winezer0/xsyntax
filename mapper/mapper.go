package mapper

import (
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/logging"
)

// MapBuilder 映射构建器，用于构建各种查找映射
type MapBuilder struct{}

// NewMapBuilder 创建新的映射构建器
func NewMapBuilder() *MapBuilder {
	return &MapBuilder{}
}

// BuildAllMaps 构建所有映射关系
func (mb *MapBuilder) BuildAllMaps(parsedInfos map[string]*symodels.ParsedInfo) *MappingResult {
	logging.Info("开始构建所有映射关系...")

	// 获取所有信息
	allGlobalMethods := mb.GetAllGlobalMethods(parsedInfos)
	allClassMethods := mb.GetAllClassMethods(parsedInfos)
	allClassInfos := mb.GetAllClassInfos(parsedInfos)

	// 合并所有方法信息
	allMethods := append(allGlobalMethods, allClassMethods...)

	// 构建映射
	mappingResult := &MappingResult{
		MethodNameToIDs:          mb.BuildMethodNameMethodIDsMap(allMethods),
		MethodIDToInfo:           mb.BuildMethodIDMethodInfoMap(allMethods),
		ClassIDToInfo:            mb.BuildClassIDClassInfoMap(allClassInfos),
		ClassMethodFullnameToIDs: mb.BuildClassMethodFullnameClassIDsMap(allClassInfos),
		ClassMethodNameToIDs:     mb.BuildClassMethodNameClassIDsMap(allClassInfos),
		ClassNameToIDs:           mb.BuildClassNameClassIDsMap(allClassInfos),
		ClassNamespaceToIDs:      mb.BuildClassNamespaceClassIDsMap(allClassInfos),
	}

	logging.Info("所有映射关系构建完成")
	return mappingResult
}
