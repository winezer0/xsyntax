package utils

import (
	"fmt"
	"os"
	"path/filepath"
)

// SaveToFile 保存内容到文件
func SaveToFile(filePath string, content []byte) error {
	dir := filepath.Dir(filePath)
	if !DirExists(dir) {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("创建目录失败: %v", err)
		}
	}
	return os.WriteFile(filePath, content, 0644)
}
