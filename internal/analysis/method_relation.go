package analysis

import (
	"strings"

	"github.com/winezer0/xsyntax/internal/logging"
	"github.com/winezer0/xsyntax/symodels"
)

// MethodRelationBuilder 方法关系构建器
type MethodRelationBuilder struct {
	mapBuilder *MapBuilder
}

// NewMethodRelationBuilder 创建新的方法关系构建器
func NewMethodRelationBuilder() *MethodRelationBuilder {
	return &MethodRelationBuilder{
		mapBuilder: NewMapBuilder(),
	}
}

// BuildMethodRelationMap 构建方法关系映射
func (mrb *MethodRelationBuilder) BuildMethodRelationMap(parsedInfos map[string]*symodels.ParsedInfo) *MethodRelationMap {
	logging.Info("开始构建方法关系映射...")

	// 获取所有信息
	allGlobalMethods := mrb.mapBuilder.GetAllGlobalMethods(parsedInfos)
	allClassInfos := mrb.mapBuilder.GetAllClassInfos(parsedInfos)

	// 构建基础映射
	relationMap := &MethodRelationMap{
		GlobalMethodIDToInfo:     mrb.mapBuilder.BuildMethodIDMethodInfoMap(allGlobalMethods),
		GlobalMethodNameToIDs:    mrb.mapBuilder.BuildMethodNameMethodIDsMap(allGlobalMethods),
		ClassIDToInfo:            mrb.mapBuilder.BuildClassIDClassInfoMap(allClassInfos),
		ClassMethodNameToIDs:     mrb.mapBuilder.BuildClassMethodNameClassIDsMap(allClassInfos),
		ClassMethodFullnameToIDs: mrb.mapBuilder.BuildClassMethodFullnameClassIDsMap(allClassInfos),
		ClassNameToIDs:           mrb.mapBuilder.BuildClassNameClassIDsMap(allClassInfos),
	}

	logging.Info("方法关系映射构建完成")
	return relationMap
}

// RepairParsedInfosCalledInfo 修补被调用函数的信息
func (mrb *MethodRelationBuilder) RepairParsedInfosCalledInfo(parsedInfos map[string]*symodels.ParsedInfo, relationMap *MethodRelationMap, importFilter bool) map[string]*symodels.ParsedInfo {
	logging.Info("开始修补被调用函数信息...")

	for _, parsedInfo := range parsedInfos {
		// 修复全局方法中的调用方法信息
		if parsedInfo.MethodInfos != nil {
			for _, methodInfo := range parsedInfo.MethodInfos {
				mrb.repairMethodCalledInfo(methodInfo, relationMap, importFilter)
			}
		}

		// 修复类方法中的调用方法信息
		if parsedInfo.ClassInfos != nil {
			for _, classInfo := range parsedInfo.ClassInfos {
				if methods, ok := classInfo[string(symodels.ClassMethods)].([]map[string]interface{}); ok {
					for _, methodInfo := range methods {
						mrb.repairMethodCalledInfo(methodInfo, relationMap, importFilter)
					}
				}
			}
		}
	}

	logging.Info("被调用函数信息修补完成")
	return parsedInfos
}

// repairMethodCalledInfo 修复单个方法的调用信息
func (mrb *MethodRelationBuilder) repairMethodCalledInfo(methodInfo map[string]interface{}, relationMap *MethodRelationMap, importFilter bool) {
	if calledMethods, ok := methodInfo[string(symodels.MethodCalledMethods)].([]map[string]interface{}); ok {
		for _, calledMethodInfo := range calledMethods {
			possibleMethods := mrb.findPossibleCalledMethods(calledMethodInfo, relationMap, importFilter)
			if len(possibleMethods) > 0 {
				calledMethodInfo[string(symodels.MethodMaySources)] = mrb.getShortMethodInfos(possibleMethods)
			}
		}
	}
}

// findPossibleCalledMethods 查找可能的被调用方法的原始信息
func (mrb *MethodRelationBuilder) findPossibleCalledMethods(calledMethodInfo map[string]interface{}, relationMap *MethodRelationMap, importFilter bool) []map[string]interface{} {
	methodType, ok := calledMethodInfo[string(symodels.MethodType)].(string)
	if !ok {
		return nil
	}

	var possibleMethods []map[string]interface{}

	switch methodType {
	case string(symodels.MethodTypeBuiltin):
		// PHP内置方法，无需查询
		logging.Debug("被调用的方法是内置方法，无需进行文件信息查询")

	case string(symodels.MethodTypeDynamic):
		// 动态方法，需要结合变量赋值进行动态分析
		logging.Debug("被调用的方法是动态方法，需要结合变量赋值进行动态分析")

	case string(symodels.MethodTypeGeneral):
		// 自定义的普通方法
		possibleMethods = mrb.findPossibleGlobalMethods(calledMethodInfo, relationMap, importFilter)

	case string(symodels.MethodTypeConstruct), string(symodels.MethodTypeMagic), string(symodels.MethodTypeClass):
		// 类方法
		possibleMethods = mrb.findPossibleClassMethods(calledMethodInfo, relationMap, importFilter)
	}

	return possibleMethods
}

// findPossibleGlobalMethods 查找可能的全局方法
func (mrb *MethodRelationBuilder) findPossibleGlobalMethods(calledMethodInfo map[string]interface{}, relationMap *MethodRelationMap, importFilter bool) []map[string]interface{} {
	methodName, ok := calledMethodInfo[string(symodels.MethodName)].(string)
	if !ok {
		return nil
	}

	// 通过方法名称查找可能的全局方法信息
	possibleMethodIDs, exists := relationMap.GlobalMethodNameToIDs[methodName]
	if !exists {
		return nil
	}

	// 获取对应的方法详情数据
	var possibleMethodInfos []map[string]interface{}
	for _, methodID := range possibleMethodIDs {
		if methodInfo, exists := relationMap.GlobalMethodIDToInfo[methodID]; exists {
			possibleMethodInfos = append(possibleMethodInfos, methodInfo)
		}
	}

	// 应用过滤器
	possibleMethodInfos = mrb.applyMethodFilters(calledMethodInfo, possibleMethodInfos, importFilter)

	return possibleMethodInfos
}

// findPossibleClassMethods 查找可能的类方法
func (mrb *MethodRelationBuilder) findPossibleClassMethods(calledMethodInfo map[string]interface{}, relationMap *MethodRelationMap, importFilter bool) []map[string]interface{} {
	var possibleClassIDs []string

	// 1. 通过完整方法名查找
	if methodFullname, ok := calledMethodInfo[string(symodels.MethodFullName)].(string); ok {
		if classIDs, exists := relationMap.ClassMethodFullnameToIDs[methodFullname]; exists {
			possibleClassIDs = classIDs
		}
	}

	// 2. 通过类名查找
	if len(possibleClassIDs) == 0 {
		if className, ok := calledMethodInfo[string(symodels.MethodClass)].(string); ok {
			if classIDs, exists := relationMap.ClassNameToIDs[className]; exists {
				possibleClassIDs = classIDs
			}
		}
	}

	// 3. 通过方法名查找（排除构造方法）
	if len(possibleClassIDs) == 0 {
		if methodType, ok := calledMethodInfo[string(symodels.MethodType)].(string); ok && methodType != string(symodels.MethodTypeConstruct) {
			if methodName, ok := calledMethodInfo[string(symodels.MethodName)].(string); ok {
				if classIDs, exists := relationMap.ClassMethodNameToIDs[methodName]; exists {
					possibleClassIDs = classIDs
				}
			}
		}
	}

	if len(possibleClassIDs) == 0 {
		return nil
	}

	// 获取可能的类信息
	var possibleClassInfos []map[string]interface{}
	for _, classID := range possibleClassIDs {
		if classInfo, exists := relationMap.ClassIDToInfo[classID]; exists {
			possibleClassInfos = append(possibleClassInfos, classInfo)
		}
	}

	// 从可能的类中获取方法信息
	possibleMethodInfos := mrb.getClassMethodsByMethodName(calledMethodInfo, possibleClassInfos)

	// 应用过滤器
	possibleMethodInfos = mrb.applyMethodFilters(calledMethodInfo, possibleMethodInfos, importFilter)

	// 如果不是本地方法，还可以通过类方法的可访问性再次进行过滤
	if isNative, ok := calledMethodInfo[string(symodels.MethodIsNative)].(bool); !ok || !isNative {
		possibleMethodInfos = mrb.filterMethodsByVisibility(possibleMethodInfos)
	}

	return possibleMethodInfos
}

// getClassMethodsByMethodName 通过被调用的方法名从可能的类信息中提取方法信息
func (mrb *MethodRelationBuilder) getClassMethodsByMethodName(calledMethodInfo map[string]interface{}, possibleClassInfos []map[string]interface{}) []map[string]interface{} {
	calledMethodName, ok1 := calledMethodInfo[string(symodels.MethodName)].(string)
	calledMethodFullname, ok2 := calledMethodInfo[string(symodels.MethodFullName)].(string)

	if !ok1 && !ok2 {
		return nil
	}

	var possibleMethodInfos []map[string]interface{}

	for _, classInfo := range possibleClassInfos {
		if methods, ok := classInfo[string(symodels.ClassMethods)].([]map[string]interface{}); ok {
			for _, methodInfo := range methods {
				methodName, nameOk := methodInfo[string(symodels.MethodName)].(string)
				methodFullname, fullnameOk := methodInfo[string(symodels.MethodFullName)].(string)

				if (fullnameOk && methodFullname == calledMethodFullname) ||
					(nameOk && methodName == calledMethodName) {
					possibleMethodInfos = append(possibleMethodInfos, methodInfo)
				}
			}
		}
	}

	return possibleMethodInfos
}

// applyMethodFilters 应用方法过滤器
func (mrb *MethodRelationBuilder) applyMethodFilters(calledMethodInfo map[string]interface{}, possibleMethodInfos []map[string]interface{}, importFilter bool) []map[string]interface{} {
	// 通过本地方法标志进行初次筛选
	if isNative, ok := calledMethodInfo[string(symodels.MethodIsNative)].(bool); ok && isNative {
		possibleMethodInfos = mrb.filterMethodsByNativeFile(calledMethodInfo, possibleMethodInfos)
	} else if importFilter {
		// 通过导入文件进行筛选
		possibleMethodInfos = mrb.filterMethodsByDepends(calledMethodInfo, possibleMethodInfos)
	}

	// 通过参数数量进行过滤
	possibleMethodInfos = mrb.filterMethodsByParamsNum(calledMethodInfo, possibleMethodInfos)

	return possibleMethodInfos
}

// filterMethodsByVisibility 通过类方法的可访问性进行过滤
func (mrb *MethodRelationBuilder) filterMethodsByVisibility(possibleMethodInfos []map[string]interface{}) []map[string]interface{} {
	var filteredMethodInfos []map[string]interface{}

	for _, methodInfo := range possibleMethodInfos {
		// 如果没有visibility表示是public类型
		visibility, ok := methodInfo[string(symodels.MethodVisibility)].(string)
		if !ok {
			visibility = string(symodels.VisibilityPublic)
		}

		if visibility != string(symodels.VisibilityPrivate) {
			filteredMethodInfos = append(filteredMethodInfos, methodInfo)
		}
	}

	return filteredMethodInfos
}

// filterMethodsByParamsNum 通过对比参数数量信息过滤可能的方法
func (mrb *MethodRelationBuilder) filterMethodsByParamsNum(calledMethodInfo map[string]interface{}, possibleMethodInfos []map[string]interface{}) []map[string]interface{} {
	calledParams, ok := calledMethodInfo[string(symodels.MethodParams)].([]interface{})
	if !ok {
		return possibleMethodInfos
	}

	var filteredMethodInfos []map[string]interface{}

	for _, methodInfo := range possibleMethodInfos {
		if params, ok := methodInfo[string(symodels.MethodParams)].([]interface{}); ok {
			if len(params) >= len(calledParams) {
				filteredMethodInfos = append(filteredMethodInfos, methodInfo)
			}
		}
	}

	return filteredMethodInfos
}

// filterMethodsByNativeFile 根据是否是本地方法文件来进行筛选
func (mrb *MethodRelationBuilder) filterMethodsByNativeFile(calledMethodInfo map[string]interface{}, possibleMethodInfos []map[string]interface{}) []map[string]interface{} {
	nativeFile, ok := calledMethodInfo[string(symodels.MethodFile)].(string)
	if !ok {
		return possibleMethodInfos
	}

	var filteredMethodInfos []map[string]interface{}

	for _, methodInfo := range possibleMethodInfos {
		if possibleFile, ok := methodInfo[string(symodels.MethodFile)].(string); ok && possibleFile == nativeFile {
			filteredMethodInfos = append(filteredMethodInfos, methodInfo)
		}
	}

	return filteredMethodInfos
}

// filterMethodsByDepends 通过导入信息和命名空间信息查找可能的路径
func (mrb *MethodRelationBuilder) filterMethodsByDepends(calledMethodInfo map[string]interface{}, possibleMethodInfos []map[string]interface{}) []map[string]interface{} {
	mayNamespaces, ok1 := calledMethodInfo[string(symodels.MethodMayNamespaces)].([]string)
	mayFiles, ok2 := calledMethodInfo[string(symodels.MethodMayFiles)].([]string)

	if (!ok1 || len(mayNamespaces) == 0) && (!ok2 || len(mayFiles) == 0) {
		return nil
	}

	var filteredByNamespace []map[string]interface{}
	var filteredByFiles []map[string]interface{}

	// 通过命名空间过滤
	if ok1 && len(mayNamespaces) > 0 {
		for _, mayNamespace := range mayNamespaces {
			for _, methodInfo := range possibleMethodInfos {
				if possibleNamespace, ok := methodInfo[string(symodels.MethodNamespace)].(string); ok {
					if strings.Contains(possibleNamespace, mayNamespace) {
						filteredByNamespace = append(filteredByNamespace, methodInfo)
					}
				}
			}
		}
	}

	// 通过文件路径过滤
	if ok2 && len(mayFiles) > 0 {
		for _, mayFile := range mayFiles {
			formattedMayFile := mrb.formatImportPath(mayFile)
			if formattedMayFile == "" {
				continue
			}

			for _, methodInfo := range possibleMethodInfos {
				if possibleFile, ok := methodInfo[string(symodels.MethodFile)].(string); ok {
					if strings.Contains(possibleFile, formattedMayFile) {
						filteredByFiles = append(filteredByFiles, methodInfo)
					}
				}
			}
		}
	}

	// 合并结果
	filteredMethodInfos := append(filteredByNamespace, filteredByFiles...)
	return filteredMethodInfos
}

// formatImportPath 格式化导入路径
func (mrb *MethodRelationBuilder) formatImportPath(rawPath string) string {
	path := rawPath

	// 替换常见的路径标识符
	replaceMap := map[string]string{
		"dirname":   "",
		"__FILE__":  "",
		"(":         "",
		")":         "",
		"ROOT_PATH": "",
	}

	for key, value := range replaceMap {
		path = strings.ReplaceAll(path, key, value)
	}

	// 处理双下划线
	if strings.Contains(path, "__") && strings.Count(path, "__")%2 == 0 {
		parts := strings.Split(path, "__")
		if len(parts) > 0 {
			path = parts[len(parts)-1]
		}
	}

	// 处理点号
	if strings.Contains(path, ".") && strings.Count(path, ".") >= 2 {
		parts := strings.SplitN(path, ".", 2)
		if len(parts) > 1 {
			path = parts[1]
		}
	}

	// 清理路径分隔符和引号
	path = strings.Trim(path, "\\/.\"'")

	// 检查结果是否合格
	if strings.Count(path, ".php") > 0 && len(path) <= 4 {
		logging.Warnf("导入路径格式化结果不合格: %s -> %s", rawPath, path)
		return ""
	}

	return path
}

// getShortMethodInfos 获取简短的方法信息
func (mrb *MethodRelationBuilder) getShortMethodInfos(possibleMethods []map[string]interface{}) map[string]string {
	shortMethodInfos := make(map[string]string)

	if len(possibleMethods) > 10 {
		// 找到的方法已经超过十个，说明查找错误
		return shortMethodInfos
	}

	for _, method := range possibleMethods {
		if methodID, ok := method[string(symodels.MethodUniqID)].(string); ok {
			if methodFile, ok := method[string(symodels.MethodFile)].(string); ok {
				shortMethodInfos[methodID] = methodFile
			}
		}
	}

	return shortMethodInfos
}

// MethodRelationMap 方法关系映射结构
type MethodRelationMap struct {
	GlobalMethodIDToInfo     map[string]map[string]interface{} // 全局方法ID -> 方法详情
	GlobalMethodNameToIDs    map[string][]string               // 全局方法名称 -> 方法ID
	ClassIDToInfo            map[string]map[string]interface{} // 类ID -> 类详情
	ClassMethodNameToIDs     map[string][]string               // 类方法名 -> 类ID
	ClassMethodFullnameToIDs map[string][]string               // 类完整方法名 -> 类ID
	ClassNameToIDs           map[string][]string               // 类名称 -> 类ID
}
