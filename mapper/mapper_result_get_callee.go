package mapper

import (
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/utils"
)

// GetCalleeMethodCodes 获取被调用方法的代码片段
// 基于 MapBuilder 构建的 MappingResult 进行快速查找，替代原有的线性遍历
func (mr *MappingResult) GetCalleeMethodCodes(methodID string) []MethodSnippet {
	if mr == nil || methodID == "" {
		return nil
	}

	// 1. 查找目标方法信息
	// 尝试从全局方法中查找
	target := mr.MethodIDToInfo[methodID]

	// 如果全局方法没找到，尝试从类方法中查找 (当前 MethodIDToInfo 实际上只包含全局方法，类方法需要额外处理或统一索引)
	// 根据 MapBuilder.BuildMethodIDMethodInfoMap 的实现，它只索引了传入的 allMethodInfos
	// 而 BuildAllMaps 中传入了 append(allGlobalMethods, allClassMethods...)
	// 所以 MethodIDToInfo 应该包含了所有有 ID 的方法（全局+类方法）
	// 如果 target 为 nil，说明 ID 不存在
	if target.UniqId == "" {
		return nil
	}

	// 2. 获取被调用方法列表
	if len(target.CalledMethods) == 0 {
		return nil
	}

	var snippets []MethodSnippet
	seenMethodIDs := make(map[string]bool)
	addSnippet := func(info symodels.MethodInfo) {
		if info.UniqId == "" || seenMethodIDs[info.UniqId] {
			return
		}
		if info.File != "" && info.Start > 0 && info.End >= info.Start {
			content := utils.ReadFileByRange(info.File, info.Start, info.End)
			snippets = append(snippets, MethodSnippet{
				MethodID:   info.UniqId,
				MethodName: info.Name,
				File:       info.File,
				StartLine:  info.Start,
				EndLine:    info.End,
				Content:    content,
			})
			seenMethodIDs[info.UniqId] = true
		}
	}

	// 3. 遍历被调用方法，使用 MappingResult 进行快速查找
	for _, cm := range target.CalledMethods {
		key := cm.FuncName
		if key == "" {
			key = cm.Name
		}
		if key == "" {
			continue
		}

		if cm.Receiver != "" && cm.FuncName != "" {
			if classIDs, exists := mr.ClassNameToIDs[cm.Receiver]; exists {
				for _, classID := range classIDs {
					if classInfo, ok := mr.ClassIDToInfo[classID]; ok {
						for _, methodInfo := range classInfo.Methods {
							if methodInfo.Name == cm.FuncName {
								addSnippet(methodInfo)
							}
						}
					}
				}
			}
		}

		if methodIDs, exists := mr.MethodNameToIDs[key]; exists {
			for _, mid := range methodIDs {
				if info, ok := mr.MethodIDToInfo[mid]; ok {
					addSnippet(info)
				}
			}
		} else if cm.Name != "" && key != cm.Name {
			if methodIDs, exists := mr.MethodNameToIDs[cm.Name]; exists {
				for _, mid := range methodIDs {
					if info, ok := mr.MethodIDToInfo[mid]; ok {
						addSnippet(info)
					}
				}
			}
		}
	}

	return snippets
}
