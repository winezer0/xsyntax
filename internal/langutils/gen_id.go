package langutils

import (
	"fmt"
	"github.com/winezer0/xutils/hashutils"
	"github.com/winezer0/xutils/utils"
)

// GetPathHash 生成路径的hash
func GetPathHash(path string) string {
	return hashutils.GetStrHashShort(utils.NormalizeFilepath(path))
}

// GenClassID 生成类唯一ID
func GenClassID(path, className string, start int) string {
	prefix := GetPathHash(path)
	return fmt.Sprintf("%s_class_%s_%d", prefix, className, start)
}

// GenMethodID 生成方法唯一ID
func GenMethodID(path, methodName string, start int) string {
	prefix := GetPathHash(path)
	return fmt.Sprintf("%s_method_%s_%d", prefix, methodName, start)
}
