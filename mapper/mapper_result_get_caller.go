package mapper

import (
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/utils"
)

// GetCallerMethodCodes 获取调用指定方法的所有方法信息（即查找谁调用了我）
// 注意：当前实现是基于简单名称匹配的朴素查找，效率相对较低（需要遍历所有方法）
// TODO: 未来可以通过构建 "被调用方法名 -> 调用者ID列表" 的反向索引来优化性能
func GetCallerMethodCodes(methodID string, mappingResult *MappingResult) []MethodSnippet {
	if methodID == "" || mappingResult == nil {
		return nil
	}

	// 1. 获取目标方法名
	targetInfo, ok := mappingResult.MethodIDToInfo[methodID]
	if !ok {
		return nil
	}
	targetName, _ := targetInfo[string(symodels.MethodName)].(string)
	if targetName == "" {
		return nil
	}

	var callers []MethodSnippet

	// 辅助函数：检查方法是否调用了目标方法
	checkMethod := func(methodInfo map[string]interface{}) {
		calledMethods, ok := methodInfo[string(symodels.MethodCalledMethods)].([]map[string]interface{})
		if !ok {
			return
		}

		for _, cm := range calledMethods {
			cname, _ := cm[string(symodels.MethodName)].(string)
			// 简单的名称匹配
			if cname == targetName {
				name, _ := methodInfo[string(symodels.MethodName)].(string)
				file, _ := methodInfo[string(symodels.MethodFile)].(string)
				s, _ := methodInfo[string(symodels.MethodStart)].(int)
				e, _ := methodInfo[string(symodels.MethodEnd)].(int)
				id, _ := methodInfo[string(symodels.MethodUniqID)].(string)

				if file != "" && s > 0 && e >= s {
					content := utils.ReadFileByRange(file, s, e)
					callers = append(callers, MethodSnippet{
						MethodID:   id,
						MethodName: name,
						File:       file,
						StartLine:  s,
						EndLine:    e,
						Content:    content,
					})
				}
				// 找到一次调用即可，避免同一个方法多次调用同一个目标导致重复添加
				break
			}
		}
	}

	// 2. 遍历所有方法查找调用者
	// MethodIDToInfo 包含了所有有ID的方法（包括全局方法和类方法）
	for _, info := range mappingResult.MethodIDToInfo {
		checkMethod(info)
	}

	return callers
}
