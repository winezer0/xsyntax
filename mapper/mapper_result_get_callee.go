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
	if target == nil {
		return nil
	}

	// 2. 获取被调用方法列表
	called, ok := target[string(symodels.MethodCalledMethods)].([]map[string]interface{})
	if !ok || len(called) == 0 {
		return nil
	}

	var snippets []MethodSnippet

	// 3. 遍历被调用方法，使用 MappingResult 进行快速查找
	for _, cm := range called {
		cname, _ := cm[string(symodels.MethodName)].(string)
		if cname == "" {
			continue
		}

		// 查找同名的所有方法（全局方法 + 类方法）
		// MappingResult.MethodNameToIDs 包含了所有方法的索引
		if methodIDs, exists := mr.MethodNameToIDs[cname]; exists {
			for _, mid := range methodIDs {
				if info, ok := mr.MethodIDToInfo[mid]; ok {
					file, _ := info[string(symodels.MethodFile)].(string)
					s, _ := info[string(symodels.MethodStart)].(int)
					e, _ := info[string(symodels.MethodEnd)].(int)
					name, _ := info[string(symodels.MethodName)].(string)

					if file != "" && s > 0 && e >= s {
						content := utils.ReadFileByRange(file, s, e)
						snippets = append(snippets, MethodSnippet{
							MethodID:   mid,
							MethodName: name,
							File:       file,
							StartLine:  s,
							EndLine:    e,
							Content:    content,
						})
					}
				}
			}
		}
	}

	return snippets
}
