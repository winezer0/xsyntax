package mapper

import "github.com/winezer0/xutils/utils"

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
	targetName := targetInfo.Name
	if targetName == "" {
		return nil
	}
	keys := []string{targetName}
	if targetInfo.Class != "" {
		keys = append(keys, targetInfo.Class+"."+targetName)
	}

	var callers []MethodSnippet
	seenCallerIDs := make(map[string]bool)

	// 2. 利用反向索引查找调用者
	for _, key := range keys {
		if callerIDs, exists := mr.CalleeToCallerIDs[key]; exists {
			for _, callerID := range callerIDs {
				if seenCallerIDs[callerID] {
					continue
				}
				if callerInfo, ok := mr.MethodIDToInfo[callerID]; ok {
					name := callerInfo.Name
					file := callerInfo.File
					s := callerInfo.Start
					e := callerInfo.End
					id := callerInfo.UniqId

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
						seenCallerIDs[callerID] = true
					}
				}
			}
		}
	}

	return callers
}
