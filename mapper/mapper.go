package mapper

import (
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/logging"
)

type MethodSnippet struct {
	MethodID   string
	MethodName string
	File       string
	StartLine  int
	EndLine    int
	Content    string
}

// MapBuilder 映射构建器，用于构建各种查找映射
type MapBuilder struct{}

// NewMapBuilder 创建新的映射构建器
func NewMapBuilder() *MapBuilder {
	return &MapBuilder{}
}

// BuildAllMaps 构建所有映射关系
func (mb *MapBuilder) BuildAllMaps(parsedInfosMap map[string]*symodels.ParsedInfo) *MappingResult {
	logging.Info("开始构建所有映射关系...")

	pc := symodels.NewParsedInfos(parsedInfosMap)

	// 获取所有信息
	allGlobalMethods := pc.GetAllGlobalMethods()
	allClassMethods := pc.GetAllClassMethods()
	allClassInfos := pc.GetAllClassInfos()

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
		FileToMethodIDs:          mb.BuildFileToMethodIDsMap(allMethods),
		CalleeToCallerIDs:        mb.BuildCalleeToCallerIDsMap(allMethods),
	}

	logging.Info("所有映射关系构建完成")
	return mappingResult
}
