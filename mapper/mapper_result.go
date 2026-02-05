package mapper

import "github.com/winezer0/xsyntax/symodels"

// MappingResult 映射结果结构
type MappingResult struct {
	MethodNameToIDs          map[string][]string               // 方法名 -> 方法ID列表
	MethodIDToInfo           map[string]map[string]interface{} // 方法ID -> 方法信息
	ClassIDToInfo            map[string]map[string]interface{} // 类ID -> 类信息
	ClassMethodFullnameToIDs map[string][]string               // 类方法全名 -> 类ID列表
	ClassMethodNameToIDs     map[string][]string               // 类方法名 -> 类ID列表
	ClassNameToIDs           map[string][]string               // 类名 -> 类ID列表
	ClassNamespaceToIDs      map[string][]string               // 类命名空间 -> 类ID列表
	FileToMethodIDs          map[string][]string               // 文件路径 -> 方法ID列表 (规范化路径)
	CalleeToCallerIDs        map[string][]string               // 被调用方法名 -> 调用者ID列表
}

// GetMethodsByName 根据方法名获取方法信息列表
func (mr *MappingResult) GetMethodsByName(methodName string) []map[string]interface{} {
	var methods []map[string]interface{}

	if methodIDs, exists := mr.MethodNameToIDs[methodName]; exists {
		for _, methodID := range methodIDs {
			if methodInfo, exists := mr.MethodIDToInfo[methodID]; exists {
				methods = append(methods, methodInfo)
			}
		}
	}

	return methods
}

// GetClassesByName 根据类名获取类信息列表
func (mr *MappingResult) GetClassesByName(className string) []map[string]interface{} {
	var classes []map[string]interface{}

	if classIDs, exists := mr.ClassNameToIDs[className]; exists {
		for _, classID := range classIDs {
			if classInfo, exists := mr.ClassIDToInfo[classID]; exists {
				classes = append(classes, classInfo)
			}
		}
	}

	return classes
}

// GetClassesByNamespace 根据命名空间获取类信息列表
func (mr *MappingResult) GetClassesByNamespace(namespace string) []map[string]interface{} {
	var classes []map[string]interface{}

	if classIDs, exists := mr.ClassNamespaceToIDs[namespace]; exists {
		for _, classID := range classIDs {
			if classInfo, exists := mr.ClassIDToInfo[classID]; exists {
				classes = append(classes, classInfo)
			}
		}
	}

	return classes
}

// FindMethodInClass 在指定类中查找方法
func (mr *MappingResult) FindMethodInClass(className, methodName string) []map[string]interface{} {
	var methods []map[string]interface{}

	classes := mr.GetClassesByName(className)
	for _, classInfo := range classes {
		if classMethods, ok := classInfo[string(symodels.ClassMethods)].([]map[string]interface{}); ok {
			for _, method := range classMethods {
				if name, ok := method[string(symodels.MethodName)].(string); ok && name == methodName {
					methods = append(methods, method)
				}
			}
		}
	}

	return methods
}

// GetStatistics 获取映射统计信息
func (mr *MappingResult) GetStatistics() map[string]int {
	return map[string]int{
		"total_methods":          len(mr.MethodIDToInfo),
		"total_classes":          len(mr.ClassIDToInfo),
		"unique_method_names":    len(mr.MethodNameToIDs),
		"unique_class_names":     len(mr.ClassNameToIDs),
		"unique_namespaces":      len(mr.ClassNamespaceToIDs),
		"class_method_fullnames": len(mr.ClassMethodFullnameToIDs),
		"class_method_names":     len(mr.ClassMethodNameToIDs),
	}
}
