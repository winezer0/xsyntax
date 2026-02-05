package mapper

import (
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/logging"
)

// BuildCalleeToCallerIDsMap 构建被调用方法名到调用者ID列表的映射 {被调用方法名:[调用者ID,调用者ID]}
// 这是反向索引，用于快速查找“谁调用了我”
func (mb *MapBuilder) BuildCalleeToCallerIDsMap(allMethodInfos []map[string]interface{}) map[string][]string {
	calleeToCallerIDs := make(map[string][]string)

	for _, callerInfo := range allMethodInfos {
		callerID, ok := callerInfo[string(symodels.MethodUniqID)].(string)
		if !ok || callerID == "" {
			continue
		}

		calledMethods, ok := callerInfo[string(symodels.MethodCalledMethods)].([]map[string]interface{})
		if !ok {
			continue
		}

		// 使用 map 去重，确保同一个 caller 只被记录一次
		seenCallees := make(map[string]bool)

		for _, callee := range calledMethods {
			calleeName, ok := callee[string(symodels.MethodName)].(string)
			if ok && calleeName != "" {
				if !seenCallees[calleeName] {
					calleeToCallerIDs[calleeName] = append(calleeToCallerIDs[calleeName], callerID)
					seenCallees[calleeName] = true
				}
			}
		}
	}

	logging.Infof("构建反向调用索引完成，包含 %d 个被调用方法名", len(calleeToCallerIDs))
	return calleeToCallerIDs
}
