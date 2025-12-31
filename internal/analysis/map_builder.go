package analysis

import (
	"github.com/winezer0/xsyntax/internal/logging"
	"github.com/winezer0/xsyntax/symodels"
)

// MapBuilder 映射构建器，用于构建各种查找映射
type MapBuilder struct{}

// NewMapBuilder 创建新的映射构建器
func NewMapBuilder() *MapBuilder {
	return &MapBuilder{}
}

// GetAllGlobalMethods 获取解析结果中的所有全局方法信息
func (mb *MapBuilder) GetAllGlobalMethods(parsedInfos map[string]*symodels.ParsedInfo) []map[string]interface{} {
	var allMethodInfos []map[string]interface{}

	for _, parsedInfo := range parsedInfos {
		if parsedInfo.MethodInfos != nil {
			allMethodInfos = append(allMethodInfos, parsedInfo.MethodInfos...)
		}
	}

	logging.Infof("获取到 %d 个全局方法", len(allMethodInfos))
	return allMethodInfos
}

// GetAllClassMethods 获取解析结果中的所有类方法信息
func (mb *MapBuilder) GetAllClassMethods(parsedInfos map[string]*symodels.ParsedInfo) []map[string]interface{} {
	var allMethodInfos []map[string]interface{}

	for _, parsedInfo := range parsedInfos {
		if parsedInfo.ClassInfos != nil {
			for _, classInfo := range parsedInfo.ClassInfos {
				if methods, ok := classInfo[string(symodels.ClassMethods)].([]map[string]interface{}); ok {
					allMethodInfos = append(allMethodInfos, methods...)
				}
			}
		}
	}

	logging.Infof("获取到 %d 个类方法", len(allMethodInfos))
	return allMethodInfos
}

// GetAllClassInfos 获取解析结果中的所有类信息
func (mb *MapBuilder) GetAllClassInfos(parsedInfos map[string]*symodels.ParsedInfo) []map[string]interface{} {
	var allClassInfos []map[string]interface{}

	for _, parsedInfo := range parsedInfos {
		if parsedInfo.ClassInfos != nil {
			allClassInfos = append(allClassInfos, parsedInfo.ClassInfos...)
		}
	}

	logging.Infof("获取到 %d 个类信息", len(allClassInfos))
	return allClassInfos
}

// BuildMethodNameMethodIDsMap 构建方法名称到方法ID列表的映射 {方法名称:[函数ID,函数ID]}
func (mb *MapBuilder) BuildMethodNameMethodIDsMap(allMethodInfos []map[string]interface{}) map[string][]string {
	methodNameMethodIDsMap := make(map[string][]string)

	for _, methodInfo := range allMethodInfos {
		methodName, ok1 := methodInfo[string(symodels.MethodName)].(string)
		methodUniqID, ok2 := methodInfo[string(symodels.MethodUniqID)].(string)

		if ok1 && ok2 && methodName != "" && methodUniqID != "" {
			methodNameMethodIDsMap[methodName] = append(methodNameMethodIDsMap[methodName], methodUniqID)
		}
	}

	logging.Infof("构建方法名映射完成，包含 %d 个方法名", len(methodNameMethodIDsMap))
	return methodNameMethodIDsMap
}

// BuildMethodIDMethodInfoMap 构建方法ID到方法信息的映射 {函数ID:方法信息}
func (mb *MapBuilder) BuildMethodIDMethodInfoMap(allMethodInfos []map[string]interface{}) map[string]map[string]interface{} {
	methodIDMethodInfoMap := make(map[string]map[string]interface{})

	for _, methodInfo := range allMethodInfos {
		methodUniqID, ok := methodInfo[string(symodels.MethodUniqID)].(string)
		if !ok || methodUniqID == "" {
			continue
		}

		// 深拷贝方法信息，移除调用方法信息以节省内存
		copyMethodInfo := make(map[string]interface{})
		for k, v := range methodInfo {
			if k != string(symodels.MethodCalledMethods) {
				copyMethodInfo[k] = v
			}
		}

		methodIDMethodInfoMap[methodUniqID] = copyMethodInfo
	}

	logging.Infof("构建方法ID映射完成，包含 %d 个方法", len(methodIDMethodInfoMap))
	return methodIDMethodInfoMap
}

// BuildClassIDClassInfoMap 构建类ID到类信息的映射 {类ID:类信息}
func (mb *MapBuilder) BuildClassIDClassInfoMap(allClassInfos []map[string]interface{}) map[string]map[string]interface{} {
	classIDClassInfoMap := make(map[string]map[string]interface{})

	for _, classInfo := range allClassInfos {
		classUniqID, ok := classInfo[string(symodels.ClassUniqID)].(string)
		if !ok || classUniqID == "" {
			continue
		}

		// 深拷贝类信息，移除方法中的调用信息
		copyClassInfo := make(map[string]interface{})
		for k, v := range classInfo {
			if k == string(symodels.ClassMethods) {
				if methods, ok := v.([]map[string]interface{}); ok {
					var copyMethods []map[string]interface{}
					for _, method := range methods {
						copyMethod := make(map[string]interface{})
						for mk, mv := range method {
							if mk != string(symodels.MethodCalledMethods) {
								copyMethod[mk] = mv
							}
						}
						copyMethods = append(copyMethods, copyMethod)
					}
					copyClassInfo[k] = copyMethods
				}
			} else {
				copyClassInfo[k] = v
			}
		}

		classIDClassInfoMap[classUniqID] = copyClassInfo
	}

	logging.Infof("构建类ID映射完成，包含 %d 个类", len(classIDClassInfoMap))
	return classIDClassInfoMap
}

// BuildClassMethodFullnameClassIDsMap 构建类方法全名到类ID列表的映射 {类方法全名:[类ID,类ID]}
func (mb *MapBuilder) BuildClassMethodFullnameClassIDsMap(allClassInfos []map[string]interface{}) map[string][]string {
	methodFullnameClassIDsMap := make(map[string][]string)

	for _, classInfo := range allClassInfos {
		classUniqID, ok := classInfo[string(symodels.ClassUniqID)].(string)
		if !ok || classUniqID == "" {
			continue
		}

		if methods, ok := classInfo[string(symodels.ClassMethods)].([]map[string]interface{}); ok {
			for _, methodInfo := range methods {
				if methodFullname, ok := methodInfo[string(symodels.MethodFullName)].(string); ok && methodFullname != "" {
					methodFullnameClassIDsMap[methodFullname] = append(methodFullnameClassIDsMap[methodFullname], classUniqID)
				}
			}
		}
	}

	logging.Infof("构建类方法全名映射完成，包含 %d 个方法全名", len(methodFullnameClassIDsMap))
	return methodFullnameClassIDsMap
}

// BuildClassMethodNameClassIDsMap 构建类方法名到类ID列表的映射 {类方法名称:[类ID,类ID]}
func (mb *MapBuilder) BuildClassMethodNameClassIDsMap(allClassInfos []map[string]interface{}) map[string][]string {
	methodNameClassIDsMap := make(map[string][]string)

	// PHP魔术方法列表
	phpMagicMethods := map[string]bool{
		"__construct":  true,
		"__destruct":   true,
		"__call":       true,
		"__callStatic": true,
		"__get":        true,
		"__set":        true,
		"__isset":      true,
		"__unset":      true,
		"__sleep":      true,
		"__wakeup":     true,
		"__toString":   true,
		"__invoke":     true,
		"__set_state":  true,
		"__clone":      true,
		"__debugInfo":  true,
	}

	for _, classInfo := range allClassInfos {
		classUniqID, ok := classInfo[string(symodels.ClassUniqID)].(string)
		if !ok || classUniqID == "" {
			continue
		}

		if methods, ok := classInfo[string(symodels.ClassMethods)].([]map[string]interface{}); ok {
			for _, methodInfo := range methods {
				if methodName, ok := methodInfo[string(symodels.MethodName)].(string); ok && methodName != "" {
					// 排除魔术方法
					if !phpMagicMethods[methodName] {
						methodNameClassIDsMap[methodName] = append(methodNameClassIDsMap[methodName], classUniqID)
					}
				}
			}
		}
	}

	logging.Infof("构建类方法名映射完成，包含 %d 个方法名", len(methodNameClassIDsMap))
	return methodNameClassIDsMap
}

// BuildClassNameClassIDsMap 构建类名到类ID列表的映射 {类名称:[类ID,类ID]}
func (mb *MapBuilder) BuildClassNameClassIDsMap(allClassInfos []map[string]interface{}) map[string][]string {
	classNameClassIDsMap := make(map[string][]string)

	for _, classInfo := range allClassInfos {
		className, ok1 := classInfo[string(symodels.ClassName)].(string)
		classUniqID, ok2 := classInfo[string(symodels.ClassUniqID)].(string)

		if ok1 && ok2 && className != "" && classUniqID != "" {
			classNameClassIDsMap[className] = append(classNameClassIDsMap[className], classUniqID)
		}
	}

	logging.Infof("构建类名映射完成，包含 %d 个类名", len(classNameClassIDsMap))
	return classNameClassIDsMap
}

// BuildClassNamespaceClassIDsMap 构建类命名空间到类ID列表的映射 {类命名空间:[类ID,类ID]}
func (mb *MapBuilder) BuildClassNamespaceClassIDsMap(allClassInfos []map[string]interface{}) map[string][]string {
	classNamespaceClassIDsMap := make(map[string][]string)

	for _, classInfo := range allClassInfos {
		classNamespace, ok1 := classInfo[string(symodels.ClassNamespace)].(string)
		classUniqID, ok2 := classInfo[string(symodels.ClassUniqID)].(string)

		if ok1 && ok2 && classNamespace != "" && classUniqID != "" {
			classNamespaceClassIDsMap[classNamespace] = append(classNamespaceClassIDsMap[classNamespace], classUniqID)
		}
	}

	logging.Infof("构建类命名空间映射完成，包含 %d 个命名空间", len(classNamespaceClassIDsMap))
	return classNamespaceClassIDsMap
}

// BuildAllMaps 构建所有映射关系
func (mb *MapBuilder) BuildAllMaps(parsedInfos map[string]*symodels.ParsedInfo) *MappingResult {
	logging.Info("开始构建所有映射关系...")

	// 获取所有信息
	allGlobalMethods := mb.GetAllGlobalMethods(parsedInfos)
	allClassMethods := mb.GetAllClassMethods(parsedInfos)
	allClassInfos := mb.GetAllClassInfos(parsedInfos)

	// 合并所有方法信息
	allMethods := append(allGlobalMethods, allClassMethods...)

	// 构建映射
	result := &MappingResult{
		MethodNameToIDs:          mb.BuildMethodNameMethodIDsMap(allMethods),
		MethodIDToInfo:           mb.BuildMethodIDMethodInfoMap(allMethods),
		ClassIDToInfo:            mb.BuildClassIDClassInfoMap(allClassInfos),
		ClassMethodFullnameToIDs: mb.BuildClassMethodFullnameClassIDsMap(allClassInfos),
		ClassMethodNameToIDs:     mb.BuildClassMethodNameClassIDsMap(allClassInfos),
		ClassNameToIDs:           mb.BuildClassNameClassIDsMap(allClassInfos),
		ClassNamespaceToIDs:      mb.BuildClassNamespaceClassIDsMap(allClassInfos),
	}

	logging.Info("所有映射关系构建完成")
	return result
}

// MappingResult 映射结果结构
type MappingResult struct {
	MethodNameToIDs          map[string][]string               // 方法名 -> 方法ID列表
	MethodIDToInfo           map[string]map[string]interface{} // 方法ID -> 方法信息
	ClassIDToInfo            map[string]map[string]interface{} // 类ID -> 类信息
	ClassMethodFullnameToIDs map[string][]string               // 类方法全名 -> 类ID列表
	ClassMethodNameToIDs     map[string][]string               // 类方法名 -> 类ID列表
	ClassNameToIDs           map[string][]string               // 类名 -> 类ID列表
	ClassNamespaceToIDs      map[string][]string               // 类命名空间 -> 类ID列表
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
