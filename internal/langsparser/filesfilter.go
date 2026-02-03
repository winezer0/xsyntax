package langsparser

import (
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/utils"
	"os"
	"path/filepath"
	"strings"
)

func shouldSkipDir(path string, exPathDirs []string) bool {
	if len(exPathDirs) == 0 {
		return false
	}
	return utils.StringHasOneKey(path, exPathDirs, true)
}
func getFileExt(path string) string {
	return strings.ToLower(filepath.Ext(path))
}

func filesFilter(projectPath string, skipDirs []string, fileExtMap map[string]symodels.LangType) ([]string, error) {
	var files []string
	err := filepath.Walk(projectPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// 跳过目录
		if info.IsDir() {
			if shouldSkipDir(path, skipDirs) {
				return filepath.SkipDir
			}
			return nil
		}

		// 检查文件扩展名
		ext := getFileExt(path)
		if _, ok := fileExtMap[ext]; ok {
			files = append(files, path)
		}

		return nil
	})
	return files, err
}
