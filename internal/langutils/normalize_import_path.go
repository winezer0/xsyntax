package langutils

import "strings"

// CleanImports 实现导入路径的统一规整与无效数据过滤。
// 接收一个导入路径字符串切片，对切片中每一个导入路径执行标准化清洗处理，过滤掉清洗后为空的无效路径，最终返回仅包含有效、标准化导入路径的新切片，
func CleanImports(arr []string) []string {
	if len(arr) == 0 {
		return arr
	}
	out := make([]string, 0, len(arr))
	for _, s := range arr {
		cs := cleanImportPath(s)
		if cs != "" {
			out = append(out, cs)
		}
	}
	return out
}

func cleanImportPath(s string) string {
	t := strings.TrimSpace(s)
	t = strings.Trim(t, "\"'")
	t = strings.TrimSpace(t)
	return t
}
