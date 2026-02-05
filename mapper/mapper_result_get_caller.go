package mapper

import (
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/utils"
)

// GetCallerMethodCodes 获取调用指定方法的所有方法信息（即查找谁调用了我）
// 优化版本：利用 CalleeToCallerIDs 反向索引进行快速查找，复杂度从 O(N) 降低到 O(1)
func (mr *MappingResult) GetCallerMethodCodes(methodID string) []MethodSnippet {
	if methodID == "" || mr == nil {
		return nil
	}

	// 1. 获取目标方法名
	targetInfo, ok := mr.MethodIDToInfo[methodID]
	if !ok {
		return nil
	}
	targetName, _ := targetInfo[string(symodels.MethodName)].(string)
	if targetName == "" {
		return nil
	}

	var callers []MethodSnippet

	// 2. 利用反向索引查找调用者
	if callerIDs, exists := mr.CalleeToCallerIDs[targetName]; exists {
		for _, callerID := range callerIDs {
			if callerInfo, ok := mr.MethodIDToInfo[callerID]; ok {
				name, _ := callerInfo[string(symodels.MethodName)].(string)
				file, _ := callerInfo[string(symodels.MethodFile)].(string)
				s, _ := callerInfo[string(symodels.MethodStart)].(int)
				e, _ := callerInfo[string(symodels.MethodEnd)].(int)
				id, _ := callerInfo[string(symodels.MethodUniqID)].(string)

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
			}
		}
	}

	return callers
}
