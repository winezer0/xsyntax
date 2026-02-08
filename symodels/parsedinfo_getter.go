package symodels

// GetMethodInfos 获取解析结果中的函数方法
func (p *ParsedInfo) GetMethodInfos() []MethodInfo {
	var methodInfos []MethodInfo

	if p == nil || p.MethodInfos == nil {
		return methodInfos
	}

	for _, methodInfo := range p.MethodInfos {
		// 重新补充 FilePath
		if methodInfo.File == "" {
			methodInfo.File = p.File
		}

		// 重新补充 UniqId
		if methodInfo.UniqId == "" {
			methodInfo.UniqId = methodInfo.UpdateMethodID()
		}

		methodInfos = append(methodInfos, methodInfo)
	}

	return methodInfos
}

// GetClassesMethodInfos 获取解析结果中的类的方法
func (p *ParsedInfo) GetClassesMethodInfos() []MethodInfo {
	var classMethods []MethodInfo

	if p == nil || p.ClassInfos == nil {
		return classMethods
	}

	for _, classInfo := range p.ClassInfos {
		for _, methodInfo := range classInfo.Methods {
			// 重新补充 FilePath
			if methodInfo.File == "" {
				methodInfo.File = p.File
			}
			// 重新补充 UniqId
			if methodInfo.UniqId == "" {
				methodInfo.UniqId = methodInfo.UpdateMethodID()
			}
			classMethods = append(classMethods, methodInfo)
		}
	}

	return classMethods
}
