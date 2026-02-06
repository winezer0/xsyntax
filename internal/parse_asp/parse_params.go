package parse_asp

import (
	"github.com/winezer0/xsyntax/symodels"
	"regexp"
	"strings"
)

// parseVBParams 解析 VBScript 参数列表
func parseVBParams(paramText string, reByRef *regexp.Regexp) []symodels.ParamInfo {
	if paramText == "" {
		return nil
	}
	parts := strings.Split(paramText, ",")
	var params []symodels.ParamInfo
	for idx, part := range parts {
		name := strings.TrimSpace(part)
		name = reByRef.ReplaceAllString(name, "")
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		var pType string
		var pDefault string
		lname := name
		if p := strings.Index(strings.ToLower(lname), " as "); p >= 0 {
			typeStr := strings.TrimSpace(lname[p+4:])
			if ep := strings.Index(typeStr, "="); ep >= 0 {
				pDefault = strings.TrimSpace(typeStr[ep+1:])
				typeStr = strings.TrimSpace(typeStr[:ep])
			}
			pType = strings.TrimSpace(typeStr)
			lname = strings.TrimSpace(lname[:p])
		}
		if eq := strings.Index(lname, "="); eq >= 0 {
			pDefault = strings.TrimSpace(lname[eq+1:])
			lname = strings.TrimSpace(lname[:eq])
		}
		name = lname
		if p := strings.IndexAny(name, "():"); p >= 0 {
			name = strings.TrimSpace(name[:p])
		}
		if name != "" {
			params = append(params, symodels.ParamInfo{
				Name:    name,
				Index:   idx,
				Type:    pType,
				Default: pDefault,
			})
		}
	}
	return params
}
