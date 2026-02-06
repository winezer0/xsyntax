package parse_asp

import (
	"github.com/winezer0/xsyntax/symodels"
	"regexp"
)

func analyzeDependentInfos(s string) []symodels.DependentInfo {
	re := regexp.MustCompile(`(?i)<!--\s*#include\s+(file|virtual)\s*=\s*"([^"]+)"\s*-->`)
	matches := re.FindAllStringSubmatch(s, -1)
	var deps []symodels.DependentInfo
	for _, m := range matches {
		if len(m) >= 3 {
			deps = append(deps, symodels.DependentInfo{
				Type:       "include",
				Identifier: m[2],
			})
		}
	}
	return deps
}
