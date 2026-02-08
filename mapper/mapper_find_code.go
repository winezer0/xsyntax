package mapper

import (
	"github.com/winezer0/xutils/logging"
	"github.com/winezer0/xutils/utils"
)

// FindFileLineMethodWithCallInfo 根据文件路径和行号定位方法，并获取该方法及其 Caller 和 Callee 的代码信息
// 相比 本实现利用 Mapper 索引加速查找
func (m *Mapper) FindFileLineMethodWithCallInfo(file string, line int) (string, []string, []string) {
	if m == nil {
		return "", nil, nil
	}

	// 1. 定位目标方法 (Target Method)
	targetMethodInfo, targetMethodID := m.FindMethodByLine(file, line)

	if targetMethodInfo.UniqId == "" {
		logging.Debugf("FindCodeByParsedInfo: Target method not found for file=%s line=%d", file, line)
		return "", nil, nil
	}

	// 2. 获取目标方法代码
	targetCode := utils.ReadFileByRange(targetMethodInfo.File, targetMethodInfo.Start, targetMethodInfo.End)

	// 3. 获取 Callee 代码 (被调用者)
	var calleeCodes []string
	// 利用已有的 GetCalleeMethodCodes 函数
	calleeSnippets := m.GetCalleeMethodCodes(targetMethodID)
	for _, snippet := range calleeSnippets {
		if snippet.Content != "" {
			calleeCodes = append(calleeCodes, snippet.Content)
		}
	}

	// 4. 获取 Caller 代码 (调用者)
	var callerCodes []string
	// 利用已有的 GetCallerMethodCodes 函数
	callerSnippets := m.GetCallerMethodCodes(targetMethodID)
	for _, snippet := range callerSnippets {
		if snippet.Content != "" {
			callerCodes = append(callerCodes, snippet.Content)
		}
	}

	return targetCode, calleeCodes, callerCodes
}
