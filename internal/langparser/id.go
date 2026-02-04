package langparser

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"

	"github.com/winezer0/xsyntax/symodels"
)

func fileHash8(path string) string {
	base := filepath.Base(path)
	h := sha256.Sum256([]byte(base))
	return hex.EncodeToString(h[:])[:8]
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
		m[string(symodels.MethodUniqID)] = prefix + "_" + generateMethodID(m)
	}
}
