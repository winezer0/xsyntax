package mapper

import "github.com/winezer0/xsyntax/symodels"

// GetMethodsByName 根据方法名获取方法信息列表
func (m *Mapper) GetMethodsByName(methodName string) []symodels.MethodInfo {
	var methods []symodels.MethodInfo

	if methodIDs, exists := m.MethodNameToIDs[methodName]; exists {
		for _, methodID := range methodIDs {
			if methodInfo, exists := m.MethodIDToInfo[methodID]; exists {
				methods = append(methods, methodInfo)
			}
		}
	}

	return methods
}

// GetClassesByName 根据类名获取类信息列表
func (m *Mapper) GetClassesByName(className string) []symodels.ClassInfo {
	var classes []symodels.ClassInfo

	if classIDs, exists := m.ClassNameToIDs[className]; exists {
		for _, classID := range classIDs {
			if classInfo, exists := m.ClassIDToInfo[classID]; exists {
				classes = append(classes, classInfo)
			}
		}
	}

	return classes
}

// GetClassesByNamespace 根据命名空间获取类信息列表
func (m *Mapper) GetClassesByNamespace(namespace string) []symodels.ClassInfo {
	var classes []symodels.ClassInfo

	if classIDs, exists := m.ClassNamespaceToIDs[namespace]; exists {
		for _, classID := range classIDs {
			if classInfo, exists := m.ClassIDToInfo[classID]; exists {
				classes = append(classes, classInfo)
			}
		}
	}

	return classes
}

// FindMethodInClass 在指定类中查找方法
func (m *Mapper) FindMethodInClass(className, methodName string) []symodels.MethodInfo {
	var methods []symodels.MethodInfo

	classes := m.GetClassesByName(className)
	for _, classInfo := range classes {
		for _, method := range classInfo.Methods {
			if method.Name == methodName {
				methods = append(methods, method)
			}
		}
	}

	return methods
}

// GetStatistics 获取映射统计信息
func (m *Mapper) GetStatistics() map[string]int {
	return map[string]int{
		"total_methods":       len(m.MethodIDToInfo),
		"total_classes":       len(m.ClassIDToInfo),
		"unique_method_names": len(m.MethodNameToIDs),
		"unique_class_names":  len(m.ClassNameToIDs),
		"unique_namespaces":   len(m.ClassNamespaceToIDs),
	}
}
