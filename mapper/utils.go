package mapper

import (
	"fmt"

	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/logging"
	"github.com/winezer0/xutils/utils"
)

// GetAllGlobalMethods 获取解析结果中的所有全局方法信息
func GetAllGlobalMethods(parsedMap map[string]*symodels.ParsedInfo) []map[string]interface{} {
	var allMethodInfos []map[string]interface{}

	for _, parsedInfo := range parsedMap {
		if parsedInfo.MethodInfos != nil {
			allMethodInfos = append(allMethodInfos, parsedInfo.MethodInfos...)
		}
	}

	logging.Infof("获取到 %d 个全局方法", len(allMethodInfos))
	return allMethodInfos
}

// GetAllClassMethods 获取解析结果中的所有类方法信息
func GetAllClassMethods(parsedMap map[string]*symodels.ParsedInfo) []map[string]interface{} {
	var allMethodInfos []map[string]interface{}

	for _, parsedInfo := range parsedMap {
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
func GetAllClassInfos(parsedMap map[string]*symodels.ParsedInfo) []map[string]interface{} {
	var allClassInfos []map[string]interface{}

	for _, parsedInfo := range parsedMap {
		if parsedInfo.ClassInfos != nil {
			allClassInfos = append(allClassInfos, parsedInfo.ClassInfos...)
		}
	}

	logging.Infof("获取到 %d 个类信息", len(allClassInfos))
	return allClassInfos
}

// GetAllGlobalCodeBlocks 获取解析结果中的所有全局代码块
func GetAllGlobalCodeBlocks(parsedMap map[string]*symodels.ParsedInfo) []MethodSnippet {
	var allSnippets []MethodSnippet

	for _, parsedInfo := range parsedMap {
		blocks := parsedInfo.GetGlobalCodeBlocks()
		for _, block := range blocks {
			content := utils.ReadFileByRange(block.File, block.StartLine, block.EndLine)
			id := fmt.Sprintf("%s_global_%d_%d", block.File, block.StartLine, block.EndLine)

			snippet := MethodSnippet{
				MethodID:   id,
				MethodName: symodels.GlobalCodeName,
				File:       block.File,
				StartLine:  block.StartLine,
				EndLine:    block.EndLine,
				Content:    content,
			}
			allSnippets = append(allSnippets, snippet)
		}
	}

	logging.Infof("获取到 %d 个全局代码块", len(allSnippets))
	return allSnippets
}
