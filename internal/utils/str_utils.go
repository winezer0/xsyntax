package utils

import (
	"strings"
)

// ToLowerKeys 将排除关键字列表全部转为小写
func ToLowerKeys(keys []string) []string {
	// 显式处理空列表，避免不必要的切片创建（虽然make空切片性能影响极小，但更直观）
	if len(keys) == 0 {
		return []string{}
	}

	lowerKeys := make([]string, len(keys))
	for i, key := range keys {
		lowerKeys[i] = strings.ToLower(key)
	}
	return lowerKeys
}

// StringHasOneKey 检查字符串 content 是否包含任意一个 keys 中的关键字
func StringHasOneKey(str string, keys []string, ignoreCase bool) bool {
	if ignoreCase {
		str = strings.ToLower(str)
		keys = ToLowerKeys(keys)
	}
	for _, key := range keys {
		if strings.Contains(str, key) {
			return true
		}
	}
	return false
}
