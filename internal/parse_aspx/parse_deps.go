package parse_aspx

import (
	"github.com/winezer0/xsyntax/symodels"
	"regexp"
)

// analyzeDependentInfos extracts directives like <%@ Page Language="C#" ... %>
func (p *ASPXLanguageParser) analyzeDependentInfos(src []byte) []symodels.DependentInfo {
	var deps []symodels.DependentInfo
	text := string(src)
	lang := detectAspxLanguage(text)
	if lang != "" {
		deps = append(deps, symodels.DependentInfo{
			Type:       "language",
			Identifier: lang,
		})
	}
	inherits := regexp.MustCompile(`(?i)<%@\s*Page[^%]*Inherits\s*=\s*["']([^"']+)["']`).FindStringSubmatch(text)
	if len(inherits) > 1 {
		deps = append(deps, symodels.DependentInfo{
			Type:       "inherit",
			Identifier: inherits[1],
		})
	}
	master := regexp.MustCompile(`(?i)<%@\s*Page[^%]*MasterPageFile\s*=\s*["']([^"']+)["']`).FindStringSubmatch(text)
	if len(master) > 1 {
		deps = append(deps, symodels.DependentInfo{
			Type:       "master",
			Identifier: master[1],
		})
	}
	codeBehind := regexp.MustCompile(`(?i)<%@\s*Page[^%]*CodeBehind\s*=\s*["']([^"']+)["']`).FindStringSubmatch(text)
	if len(codeBehind) > 1 {
		deps = append(deps, symodels.DependentInfo{
			Type:       "codeBehind",
			Identifier: codeBehind[1],
		})
	}
	return deps
}
