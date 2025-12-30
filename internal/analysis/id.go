package analysis

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"

	"github.com/winezer0/xsyntax/models"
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
		name, _ := m[string(models.MethodName)].(string)
		start, _ := m[string(models.MethodStart)].(int)
		if name == "" || start == 0 {
			continue
		}
		m[string(models.MethodUniqID)] = prefix + "_" + generateMethodID(m)
	}
}
