package mapper

import (
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/utils"
	"path/filepath"
)

// GetCalleeMethodCodes 获取被调用方法的代码片段
// 基于 Mapper 进行快速查找，替代原有的线性遍历
func (m *Mapper) GetCalleeMethodCodes(methodID string) []MethodSnippet {
	if m == nil || methodID == "" {
		return nil
	}

	// 1. 查找目标方法信息
	// 尝试从全局方法中查找
	target := m.MethodIDToInfo[methodID]

	// 如果全局方法没找到，尝试从类方法中查找 (当前 MethodIDToInfo 实际上只包含全局方法，类方法需要额外处理或统一索引)
	// 根据 BuildMethodIDMethodInfoMap 的实现，它只索引了传入的 allMethodInfos
	// 而 NewMapper 中传入了 append(allGlobalMethods, allClassMethods...)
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

	// 3. 遍历被调用方法，使用 Mapper 进行快速查找
	for _, cm := range target.CalledMethods {
		key := cm.FuncName
		if key == "" {
			key = cm.Name
		}
		if key == "" {
			continue
		}

		if cm.Receiver != "" && cm.FuncName != "" {
			if classIDs, exists := m.ClassNameToIDs[cm.Receiver]; exists {
				for _, classID := range classIDs {
					if classInfo, ok := m.ClassIDToInfo[classID]; ok {
						for _, methodInfo := range classInfo.Methods {
							if methodInfo.Name == cm.FuncName {
								addSnippet(methodInfo)
							}
						}
					}
				}
			}
		}

		if methodIDs, exists := m.MethodNameToIDs[key]; exists {
			for _, mid := range methodIDs {
				if info, ok := m.MethodIDToInfo[mid]; ok {
					addSnippet(info)
				}
			}
		} else if cm.Name != "" && key != cm.Name {
			if methodIDs, exists := m.MethodNameToIDs[cm.Name]; exists {
				for _, mid := range methodIDs {
					if info, ok := m.MethodIDToInfo[mid]; ok {
						addSnippet(info)
					}
				}
			}
		}
	}

	return snippets
}

// GetCallerMethodCodes 获取调用指定方法的所有方法信息（即查找谁调用了我）
// 优化版本：利用 CalleeToCallerIDs 反向索引进行快速查找，复杂度从 O(N) 降低到 O(1)
func (m *Mapper) GetCallerMethodCodes(methodID string) []MethodSnippet {
	if methodID == "" || m == nil {
		return nil
	}

	// 1. 获取目标方法名
	targetInfo, ok := m.MethodIDToInfo[methodID]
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
		if callerIDs, exists := m.CalleeToCallerIDs[key]; exists {
			for _, callerID := range callerIDs {
				if seenCallerIDs[callerID] {
					continue
				}
				if callerInfo, ok := m.MethodIDToInfo[callerID]; ok {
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

// FindMethodByLine 根据文件路径和行号查找对应的方法信息
// 优先使用绝对路径匹配，其次尝试文件名匹配
// 优化：利用 FileToMethodIDs 索引加速查找
func (m *Mapper) FindMethodByLine(file string, line int) (symodels.MethodInfo, string) {
	if m == nil {
		return symodels.MethodInfo{}, ""
	}

	searchFile := utils.NormalizeFilepath(file)

	// 1. 尝试使用 FileToMethodIDs 索引进行精确查找
	if m.FileToMethodIDs != nil {
		// 尝试直接匹配路径
		if methodIDs, ok := m.FileToMethodIDs[searchFile]; ok {
			if info, id := checkMethodsInRange(m, methodIDs, line); info.UniqId != "" {
				return info, id
			}
		}

		// 2. 如果直接匹配失败，尝试遍历所有文件索引进行弱匹配 (文件名匹配)
		// 这比遍历所有 MethodIDToInfo 要快，因为文件数远少于方法数
		baseName := filepath.Base(searchFile)
		for filePath, methodIDs := range m.FileToMethodIDs {
			// 如果路径已经是精确匹配，上面已经处理过了
			if filePath == searchFile {
				continue
			}

			if filepath.Base(filePath) == baseName {
				if info, id := checkMethodsInRange(m, methodIDs, line); info.UniqId != "" {
					return info, id
				}
			}
		}

		// 如果索引查找都失败，且索引存在，说明确实找不到，无需回退到全量遍历
		// 因为 FileToMethodIDs 覆盖了所有方法
		return symodels.MethodInfo{}, ""
	}

	// 3. 回退：如果索引不存在（旧逻辑），遍历所有方法 ID 进行查找
	baseName := filepath.Base(searchFile)
	for id, info := range m.MethodIDToInfo {
		if info.File == "" {
			continue
		}
		normalizedPath := utils.NormalizeFilepath(info.File)
		match := false

		if normalizedPath == searchFile {
			match = true
		} else if filepath.Base(normalizedPath) == baseName {
			match = true
		}

		if match {
			if line >= info.Start && line <= info.End {
				return info, id
			}
		}
	}

	return symodels.MethodInfo{}, ""
}

// checkMethodsInRange 检查给定 ID 列表中是否有方法包含指定行号
func checkMethodsInRange(m *Mapper, methodIDs []string, line int) (symodels.MethodInfo, string) {
	methodIDToInfo := m.MethodIDToInfo
	for _, id := range methodIDs {
		if info, ok := methodIDToInfo[id]; ok {
			if line >= info.Start && line <= info.End {
				return info, id
			}
		}
	}
	return symodels.MethodInfo{}, ""
}
