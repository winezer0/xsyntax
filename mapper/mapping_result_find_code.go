package mapper

import (
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/logging"
	"github.com/winezer0/xutils/utils"
)

// FindMethodCodeCalleeCallerInfo 根据文件路径和行号定位方法，并获取该方法及其 Caller 和 Callee 的代码信息
// 相比 本实现利用 MappingResult 索引加速查找
func (mr *MappingResult) FindMethodCodeCalleeCallerInfo(file string, line int) (string, []string, []string) {
	if mr == nil {
		return "", nil, nil
	}

	// 1. 定位目标方法 (Target Method)
	// 复用 mapping_result_method_finder.go 中的查找逻辑
	targetMethodInfo, targetMethodID := mr.FindMethodByLine(file, line)

	if targetMethodInfo == nil {
		logging.Debugf("FindCodeByParsedInfo: Target method not found for file=%s line=%d", file, line)
		return "", nil, nil
	}

	// 2. 获取目标方法代码
	targetFile, _ := targetMethodInfo[string(symodels.MethodFile)].(string)
	targetStart, _ := targetMethodInfo[string(symodels.MethodStart)].(int)
	targetEnd, _ := targetMethodInfo[string(symodels.MethodEnd)].(int)

	targetCode := utils.ReadFileByRange(targetFile, targetStart, targetEnd)

	// 3. 获取 Callee 代码 (被调用者)
	var calleeCodes []string
	// 利用已有的 GetCalleeMethodCodes 函数
	calleeSnippets := mr.GetCalleeMethodCodes(targetMethodID)
	for _, snippet := range calleeSnippets {
		if snippet.Content != "" {
			calleeCodes = append(calleeCodes, snippet.Content)
		}
	}

	// 4. 获取 Caller 代码 (调用者)
	var callerCodes []string
	// 利用已有的 GetCallerMethodCodes 函数
	callerSnippets := GetCallerMethodCodes(targetMethodID, mr)
	for _, snippet := range callerSnippets {
		if snippet.Content != "" {
			callerCodes = append(callerCodes, snippet.Content)
		}
	}

	return targetCode, calleeCodes, callerCodes
}
