package langutils

import (
	"fmt"
	"github.com/winezer0/xsyntax/symodels"
)

// GenerateClassID 生成类唯一ID
func GenerateClassID(classInfo map[string]interface{}) string {
	name, _ := classInfo[string(symodels.ClassName)].(string)
	start, _ := classInfo[string(symodels.ClassStart)].(int)
	return fmt.Sprintf("class_%s_%d", name, start)
}
