package langutils

// NormalizeFullName 生成类方法的完整名称
func NormalizeFullName(className, methodName string) string {
	if className == "" || methodName == "" {
		return ""
	}
	return className + "." + methodName
}
