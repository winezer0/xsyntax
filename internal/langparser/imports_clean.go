package langparser

import "strings"

func CleanImportPath(s string) string {
	t := strings.TrimSpace(s)
	t = strings.Trim(t, "\"'")
	t = strings.TrimSpace(t)
	return t
}

func CleanImports(arr []string) []string {
	if len(arr) == 0 {
		return arr
	}
	out := make([]string, 0, len(arr))
	for _, s := range arr {
		cs := CleanImportPath(s)
		if cs != "" {
			out = append(out, cs)
		}
	}
	return out
}
