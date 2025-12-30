package syntax

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/winezer0/xsyntax/internal/analysis"
	"github.com/winezer0/xsyntax/internal/logging"
)

// FindCodeByParsedInfo 根据解析信息找到源码信息 // TODO 实现调用流分析
func FindCodeByParsedInfo(vulnFile string, vulnLine int, projectPath string, parsedInfos map[string]*analysis.ParsedInfo) (string, []string, []string) {
	// 统一路径格式，处理Windows反斜杠问题
	vulnFile = strings.ReplaceAll(vulnFile, "\\", "/")

	// 调试：打印parsedInfos中的所有文件路径
	logging.Debugf("parsedInfos中的文件路径: %v", reflect.ValueOf(parsedInfos).MapKeys())
	logging.Debugf("要查找的文件路径: %s", vulnFile)

	// 查找对应的解析信息
	var parsedInfo *analysis.ParsedInfo
	var ok bool

	// 1. 尝试直接匹配路径
	parsedInfo, ok = parsedInfos[vulnFile]
	if !ok {
		// 2. 尝试匹配文件名
		vulnFileName := filepath.Base(vulnFile)
		logging.Debugf("尝试匹配文件名: %s", vulnFileName)
		for path, info := range parsedInfos {
			parsedFileName := filepath.Base(strings.ReplaceAll(path, "\\", "/"))
			if parsedFileName == vulnFileName {
				parsedInfo = info
				ok = true
				logging.Debugf("通过文件名匹配找到文件: %s", path)
				break
			}
		}
	}

	// 3. 如果还是没找到，尝试读取parsedInfos中唯一的文件（如果只有一个文件）
	if !ok && len(parsedInfos) == 1 {
		logging.Debugf("parsedInfos中只有一个文件，直接使用")
		for _, info := range parsedInfos {
			parsedInfo = info
			ok = true
			break
		}
	}

	if !ok {
		logging.Debugf("未找到对应的解析信息: %s", vulnFile)
		return "", nil, nil
	}
	logging.Debugf("找到解析信息，MethodInfos数量: %d", len(parsedInfo.MethodInfos))

	// 查找包含漏洞行的方法
	var methodInfo map[string]interface{}
	// 调试：打印所有方法信息
	logging.Debugf("所有方法信息: %v", parsedInfo.MethodInfos)
	for _, m := range parsedInfo.MethodInfos {
		start, _ := m["start_line"].(int)
		end, _ := m["end_line"].(int)
		logging.Debugf("方法名: %v, 开始行: %d, 结束行: %d, 漏洞行: %d", m["name"], start, end, vulnLine)
		if vulnLine >= start && vulnLine <= end {
			methodInfo = m
			break
		}
	}

	if methodInfo == nil {
		return "", nil, nil
	}

	// 读取文件内容
	// vulnFile已经是完整的文件路径，直接使用
	logging.Debugf("直接读取vulnFile: %s", vulnFile)
	content, err := os.ReadFile(vulnFile)
	if err != nil {
		// 如果直接读取失败，尝试使用基本文件名
		fallbackPath := filepath.Join(filepath.Dir(projectPath), filepath.Base(vulnFile))
		fallbackPath = strings.ReplaceAll(fallbackPath, "\\", "/")
		logging.Debugf("尝试回退路径: %s", fallbackPath)
		content, err = os.ReadFile(fallbackPath)
		if err != nil {
			logging.Debugf("读取文件失败: %v", err)
			return "", nil, nil
		}
	}
	logging.Debugf("成功读取文件，行数: %d", len(strings.Split(string(content), "\n")))
	lines := strings.Split(string(content), "\n")

	// 获取方法代码
	methodStart, _ := methodInfo["start_line"].(int)
	methodEnd, _ := methodInfo["end_line"].(int)

	// 确保行号在有效范围内
	if methodStart <= 0 || methodEnd > len(lines) {
		return "", nil, nil
	}

	methodCode := strings.Join(lines[methodStart-1:methodEnd], "\n")

	// 获取被调用的方法代码
	var calleeCodes []string
	if calledMethods, ok := methodInfo["called_methods"].([]map[string]interface{}); ok {
		// 查找被调用方法的详细信息
		for _, call := range calledMethods {
			callMethodName, _ := call["name"].(string)
			callFile, _ := call["file"].(string)

			if callMethodName != "" {
				// 确定要查找的文件（如果没有指定文件，则在当前文件中查找）
				targetFile := callFile
				if targetFile == "" {
					targetFile = vulnFile
				}

				// 在对应文件中查找被调用方法
				var calledParsedInfo *analysis.ParsedInfo
				var found bool

				// 1. 尝试直接匹配路径
				calledParsedInfo, found = parsedInfos[targetFile]
				if !found {
					// 2. 如果还是没找到，尝试读取parsedInfos中唯一的文件（如果只有一个文件）
					if len(parsedInfos) == 1 {
						for _, info := range parsedInfos {
							calledParsedInfo = info
							found = true
							break
						}
					}
				}

				if found {
					for _, calledMethod := range calledParsedInfo.MethodInfos {
						name, _ := calledMethod["name"].(string)
						if name == callMethodName {
							// 获取被调用方法的代码
							calledStart, _ := calledMethod["start_line"].(int)
							calledEnd, _ := calledMethod["end_line"].(int)

							if calledStart > 0 && calledEnd > 0 {
								// 读取被调用方法所在文件
								var calledFilePath string
								if callFile != "" {
									calledFilePath = filepath.Join(projectPath, callFile)
								} else {
									calledFilePath = vulnFile // 当前文件
								}
								calledFilePath = strings.ReplaceAll(calledFilePath, "\\", "/")
								calledContent, err := os.ReadFile(calledFilePath)
								if err == nil {
									calledLines := strings.Split(string(calledContent), "\n")
									if calledStart <= len(calledLines) && calledEnd <= len(calledLines) {
										calledMethodCode := strings.Join(calledLines[calledStart-1:calledEnd], "\n")
										calleeCodes = append(calleeCodes, calledMethodCode)
									}
								}
							}
							break
						}
					}
				}
			}
		}
	}

	// 获取调用当前方法的方法代码
	var callerCodes []string
	currentMethodName, _ := methodInfo["name"].(string)
	if currentMethodName != "" {
		// 遍历所有解析信息，查找调用当前方法的方法
		for file, fileParsedInfo := range parsedInfos {
			for _, method := range fileParsedInfo.MethodInfos {
				// 检查当前方法是否调用了包含漏洞的方法
				if calledMethods, ok := method["called_methods"].([]map[string]interface{}); ok {
					for _, call := range calledMethods {
						callMethodName, _ := call["name"].(string)
						callFile, _ := call["file"].(string)

						// 统一路径格式
						normalizedCallFile := strings.ReplaceAll(callFile, "\\", "/")
						// 如果调用的方法名与当前方法名一致，并且调用文件是当前文件或未指定（同一文件）
						if callMethodName == currentMethodName && (normalizedCallFile == "" || strings.EqualFold(normalizedCallFile, vulnFile)) {
							// 获取调用方法的代码
							callingStart, _ := method["start_line"].(int)
							callingEnd, _ := method["end_line"].(int)

							if callingStart > 0 && callingEnd > 0 {
								// 读取调用方法所在文件
								callingFilePath := filepath.Join(projectPath, file)
								callingContent, err := os.ReadFile(callingFilePath)
								if err == nil {
									callingLines := strings.Split(string(callingContent), "\n")
									if callingStart <= len(callingLines) && callingEnd <= len(callingLines) {
										callingMethodCode := strings.Join(callingLines[callingStart-1:callingEnd], "\n")
										callerCodes = append(callerCodes, callingMethodCode)
									}
								}
							}
							break
						}
					}
				}
			}
		}
	}

	return methodCode, calleeCodes, callerCodes
}
