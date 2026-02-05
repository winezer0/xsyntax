package mapper

import (
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/logging"
	"github.com/winezer0/xutils/utils"
)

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

		// 深拷贝方法信息
		// 注意：不要移除 CalledMethods，因为查找 Caller 时需要用到
		copyMethodInfo := make(map[string]interface{})
		for k, v := range methodInfo {
			copyMethodInfo[k] = v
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

// BuildFileToMethodIDsMap 构建文件路径到方法ID列表的映射 {文件路径:[函数ID,函数ID]}
// 路径将被规范化（反斜杠转正斜杠）
func (mb *MapBuilder) BuildFileToMethodIDsMap(allMethodInfos []map[string]interface{}) map[string][]string {
	fileToMethodIDsMap := make(map[string][]string)

	for _, methodInfo := range allMethodInfos {
		methodFile, ok1 := methodInfo[string(symodels.MethodFile)].(string)
		methodUniqID, ok2 := methodInfo[string(symodels.MethodUniqID)].(string)

		if ok1 && ok2 && methodFile != "" && methodUniqID != "" {
			normalizedPath := utils.NormalizeFilepath(methodFile)
			fileToMethodIDsMap[normalizedPath] = append(fileToMethodIDsMap[normalizedPath], methodUniqID)
		}
	}

	logging.Infof("构建文件索引映射完成，包含 %d 个文件", len(fileToMethodIDsMap))
	return fileToMethodIDsMap
}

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
