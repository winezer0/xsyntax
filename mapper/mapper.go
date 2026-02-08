package mapper

import (
	"fmt"
	"github.com/winezer0/xsyntax/langsparser"
	"github.com/winezer0/xsyntax/symodels"
)

// Mapper 映射结果结构
type Mapper struct {
	ParsedInfoMap       map[string]*symodels.ParsedInfo `json:"ParsedInfoMap,omitempty"`       // 文件语法解析结果
	MethodIDToInfo      map[string]symodels.MethodInfo  `json:"methodIDToInfo,omitempty"`      // 方法ID -> 方法信息
	ClassIDToInfo       map[string]symodels.ClassInfo   `json:"classIDToInfo,omitempty"`       // 类ID -> 类信息
	MethodNameToIDs     map[string][]string             `json:"methodNameToIDs,omitempty"`     // 方法名 -> 方法ID列表
	ClassNameToIDs      map[string][]string             `json:"classNameToIDs,omitempty"`      // 类名 -> 类ID列表
	ClassNamespaceToIDs map[string][]string             `json:"classNamespaceToIDs,omitempty"` // 类命名空间 -> 类ID列表
	FileToMethodIDs     map[string][]string             `json:"fileToMethodIDs,omitempty"`     // 文件路径 -> 方法ID列表 (规范化路径)
	CalleeToCallerIDs   map[string][]string             `json:"calleeToCallerIDs,omitempty"`   // 被调用方法名 -> 调用者ID列表
}

// NewMapper 构建所有映射关系
func NewMapper(parsedInfoMap map[string]*symodels.ParsedInfo) *Mapper {
	// 构建映射
	m := &Mapper{
		ParsedInfoMap: parsedInfoMap,
	}
	// 获取所有类信息
	allClassInfos := m.GetAllClassInfos()

	// 获取并合并所有方法信息
	allGlobalMethods := m.GetAllGlobalMethods()
	allClassMethods := m.GetAllClassMethods()
	allMethods := append(allGlobalMethods, allClassMethods...)
	allMethods = DedupMethodInfos(allMethods)

	// 构建映射
	m = &Mapper{
		ParsedInfoMap:       parsedInfoMap,
		MethodNameToIDs:     BuildMethodNameMethodIDsMap(allMethods),
		MethodIDToInfo:      BuildMethodIDMethodInfoMap(allMethods),
		ClassIDToInfo:       BuildClassIDClassInfoMap(allClassInfos),
		ClassNameToIDs:      BuildClassNameClassIDsMap(allClassInfos),
		ClassNamespaceToIDs: BuildClassNamespaceClassIDsMap(allClassInfos),
		FileToMethodIDs:     BuildFileToMethodIDsMap(allMethods),
		CalleeToCallerIDs:   BuildCalleeToCallerIDsMap(allMethods),
	}

	return m
}

func NewMapperWithParse(projectName, projectPath, cacheFile string, workers int, skipDirs, languages []string) (*Mapper, error) {
	parserConfig := symodels.NewParserConfig(projectName, projectPath, workers, skipDirs, []string{}, cacheFile)
	parserInstance, err := langsparser.NewLangsParser(parserConfig)
	parsedInfos, err := parserInstance.ParseProject(projectPath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse code: %w", err)
	}

	// 2. 构建 Mapper
	m := NewMapper(parsedInfos)

	return m, nil
}
