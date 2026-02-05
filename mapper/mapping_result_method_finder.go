package mapper

import (
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/utils"
	"path/filepath"
)

// FindMethodByLine 根据文件路径和行号查找对应的方法信息
// 优先使用绝对路径匹配，其次尝试文件名匹配
// 优化：利用 FileToMethodIDs 索引加速查找
func (mr *MappingResult) FindMethodByLine(file string, line int) (map[string]interface{}, string) {
	if mr == nil {
		return nil, ""
	}

	searchFile := utils.NormalizeFilepath(file)

	// 1. 尝试使用 FileToMethodIDs 索引进行精确查找
	if mr.FileToMethodIDs != nil {
		// 尝试直接匹配路径
		if methodIDs, ok := mr.FileToMethodIDs[searchFile]; ok {
			if info, id := checkMethodsInRange(mr, methodIDs, line); info != nil {
				return info, id
			}
		}

		// 2. 如果直接匹配失败，尝试遍历所有文件索引进行弱匹配 (文件名匹配)
		// 这比遍历所有 MethodIDToInfo 要快，因为文件数远少于方法数
		baseName := filepath.Base(searchFile)
		for filePath, methodIDs := range mr.FileToMethodIDs {
			// 如果路径已经是精确匹配，上面已经处理过了
			if filePath == searchFile {
				continue
			}

			if filepath.Base(filePath) == baseName {
				if info, id := checkMethodsInRange(mr, methodIDs, line); info != nil {
					return info, id
				}
			}
		}

		// 如果索引查找都失败，且索引存在，说明确实找不到，无需回退到全量遍历
		// 因为 FileToMethodIDs 覆盖了所有方法
		return nil, ""
	}

	// 3. 回退：如果索引不存在（旧逻辑），遍历所有方法 ID 进行查找
	baseName := filepath.Base(searchFile)
	for id, info := range mr.MethodIDToInfo {
		methodFile, ok := info[string(symodels.MethodFile)].(string)
		if !ok {
			continue
		}

		normalizedPath := utils.NormalizeFilepath(methodFile)
		match := false

		if normalizedPath == searchFile {
			match = true
		} else if filepath.Base(normalizedPath) == baseName {
			match = true
		}

		if match {
			start, _ := info[string(symodels.MethodStart)].(int)
			end, _ := info[string(symodels.MethodEnd)].(int)
			if line >= start && line <= end {
				return info, id
			}
		}
	}

	return nil, ""
}

// checkMethodsInRange 检查给定 ID 列表中是否有方法包含指定行号
func checkMethodsInRange(mappingResult *MappingResult, methodIDs []string, line int) (map[string]interface{}, string) {
	methodIDToInfo := mappingResult.MethodIDToInfo
	for _, id := range methodIDs {
		if info, ok := methodIDToInfo[id]; ok {
			start, _ := info[string(symodels.MethodStart)].(int)
			end, _ := info[string(symodels.MethodEnd)].(int)
			if line >= start && line <= end {
				return info, id
			}
		}
	}
	return nil, ""
}
