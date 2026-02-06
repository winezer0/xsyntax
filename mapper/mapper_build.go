package mapper

import (
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/logging"
	"github.com/winezer0/xutils/utils"
	"path/filepath"
	"strings"
)

// BuildMethodNameMethodIDsMap 构建方法名称到方法ID列表的映射 {方法名称:[函数ID,函数ID]}
func (mb *MapBuilder) BuildMethodNameMethodIDsMap(allMethodInfos []symodels.MethodInfo) map[string][]string {
	methodNameMethodIDsMap := make(map[string][]string)

	for _, methodInfo := range allMethodInfos {
		if methodInfo.Name != "" && methodInfo.UniqId != "" {
			methodNameMethodIDsMap[methodInfo.Name] = append(methodNameMethodIDsMap[methodInfo.Name], methodInfo.UniqId)
		}
	}

	logging.Infof("构建方法名映射完成，包含 %d 个方法名", len(methodNameMethodIDsMap))
	return methodNameMethodIDsMap
}

// BuildMethodIDMethodInfoMap 构建方法ID到方法信息的映射 {函数ID:方法信息}
func (mb *MapBuilder) BuildMethodIDMethodInfoMap(allMethodInfos []symodels.MethodInfo) map[string]symodels.MethodInfo {
	methodIDMethodInfoMap := make(map[string]symodels.MethodInfo)

	for _, methodInfo := range allMethodInfos {
		if methodInfo.UniqId == "" {
			continue
		}
		methodIDMethodInfoMap[methodInfo.UniqId] = methodInfo
	}

	logging.Infof("构建方法ID映射完成，包含 %d 个方法", len(methodIDMethodInfoMap))
	return methodIDMethodInfoMap
}

// BuildClassIDClassInfoMap 构建类ID到类信息的映射 {类ID:类信息}
func (mb *MapBuilder) BuildClassIDClassInfoMap(allClassInfos []symodels.ClassInfo) map[string]symodels.ClassInfo {
	classIDClassInfoMap := make(map[string]symodels.ClassInfo)

	for _, classInfo := range allClassInfos {
		if classInfo.UniqID == "" {
			continue
		}
		copyClassInfo := classInfo
		if len(copyClassInfo.Methods) > 0 {
			var methods []symodels.MethodInfo
			for _, m := range copyClassInfo.Methods {
				methods = append(methods, m)
			}
			copyClassInfo.Methods = methods
		}
		classIDClassInfoMap[classInfo.UniqID] = copyClassInfo
	}

	logging.Infof("构建类ID映射完成，包含 %d 个类", len(classIDClassInfoMap))
	return classIDClassInfoMap
}

// BuildClassNameClassIDsMap 构建类名到类ID列表的映射 {类名称:[类ID,类ID]}
func (mb *MapBuilder) BuildClassNameClassIDsMap(allClassInfos []symodels.ClassInfo) map[string][]string {
	classNameClassIDsMap := make(map[string][]string)

	for _, classInfo := range allClassInfos {
		if classInfo.Name != "" && classInfo.UniqID != "" {
			classNameClassIDsMap[classInfo.Name] = append(classNameClassIDsMap[classInfo.Name], classInfo.UniqID)
		}
	}

	logging.Infof("构建类名映射完成，包含 %d 个类名", len(classNameClassIDsMap))
	return classNameClassIDsMap
}

// BuildClassNamespaceClassIDsMap 构建类命名空间到类ID列表的映射 {类命名空间:[类ID,类ID]}
func (mb *MapBuilder) BuildClassNamespaceClassIDsMap(allClassInfos []symodels.ClassInfo) map[string][]string {
	classNamespaceClassIDsMap := make(map[string][]string)

	for _, classInfo := range allClassInfos {
		if classInfo.UniqID == "" {
			continue
		}
		namespace := ""
		if classInfo.FullName != "" {
			if idx := strings.LastIndex(classInfo.FullName, "."); idx > 0 {
				namespace = classInfo.FullName[:idx]
			}
		}
		if namespace == "" && classInfo.Pkg != "" {
			namespace = classInfo.Pkg
		}
		if namespace == "" && classInfo.Name != "" {
			ext := strings.ToLower(filepath.Ext(classInfo.File))
			if ext == ".aspx" {
				namespace = classInfo.Name
			}
		}
		if namespace == "" {
			continue
		}
		classNamespaceClassIDsMap[namespace] = append(classNamespaceClassIDsMap[namespace], classInfo.UniqID)
	}

	logging.Infof("构建类命名空间映射完成，包含 %d 个命名空间", len(classNamespaceClassIDsMap))
	return classNamespaceClassIDsMap
}

// BuildFileToMethodIDsMap 构建文件路径到方法ID列表的映射 {文件路径:[函数ID,函数ID]}
// 路径将被规范化（反斜杠转正斜杠）
func (mb *MapBuilder) BuildFileToMethodIDsMap(allMethodInfos []symodels.MethodInfo) map[string][]string {
	fileToMethodIDsMap := make(map[string][]string)

	for _, methodInfo := range allMethodInfos {
		if methodInfo.File != "" && methodInfo.UniqId != "" {
			normalizedPath := utils.NormalizeFilepath(methodInfo.File)
			fileToMethodIDsMap[normalizedPath] = append(fileToMethodIDsMap[normalizedPath], methodInfo.UniqId)
		}
	}

	logging.Infof("构建文件索引映射完成，包含 %d 个文件", len(fileToMethodIDsMap))
	return fileToMethodIDsMap
}

// BuildCalleeToCallerIDsMap 构建被调用方法名到调用者ID列表的映射 {被调用方法名:[调用者ID,调用者ID]}
// 这是反向索引，用于快速查找“谁调用了我”
func (mb *MapBuilder) BuildCalleeToCallerIDsMap(allMethodInfos []symodels.MethodInfo) map[string][]string {
	calleeToCallerIDs := make(map[string][]string)

	for _, callerInfo := range allMethodInfos {
		if callerInfo.UniqId == "" {
			continue
		}

		if len(callerInfo.CalledMethods) == 0 {
			continue
		}

		seenCallees := make(map[string]bool)

		for _, callee := range callerInfo.CalledMethods {
		key := ""
		if callee.Receiver != "" && callee.FuncName != "" {
			key = callee.Receiver + "." + callee.FuncName
		} else if callee.FuncName != "" {
			key = callee.FuncName
		} else {
			key = callee.Name
		}
		if key == "" {
				continue
			}
			if !seenCallees[key] {
				calleeToCallerIDs[key] = append(calleeToCallerIDs[key], callerInfo.UniqId)
				seenCallees[key] = true
			}
		}
	}

	logging.Infof("构建反向调用索引完成，包含 %d 个被调用方法名", len(calleeToCallerIDs))
	return calleeToCallerIDs
}
