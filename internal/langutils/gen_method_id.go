package langutils

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/winezer0/xsyntax/symodels"
	"path/filepath"
)

func fileHash8(path string) string {
	base := filepath.Base(path)
	h := sha256.Sum256([]byte(base))
	return hex.EncodeToString(h[:])[:8]
}

// GenerateMethodID 生成方法唯一ID
func GenerateMethodID(methodInfo map[string]interface{}) string {
	name, _ := methodInfo[string(symodels.MethodName)].(string)
	start, _ := methodInfo[string(symodels.MethodStart)].(int)
	return fmt.Sprintf("method_%s_%d", name, start)
}

func RewriteMethodIDs(filePath string, methods []map[string]interface{}) {
	if len(methods) == 0 {
		return
	}
	prefix := fileHash8(filePath)
	for _, m := range methods {
		name, _ := m[string(symodels.MethodName)].(string)
		start, _ := m[string(symodels.MethodStart)].(int)
		if name == "" || start == 0 {
			continue
		}
		m[string(symodels.MethodUniqID)] = prefix + "_" + GenerateMethodID(m)
	}
}
