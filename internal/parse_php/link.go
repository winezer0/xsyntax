package parse_php

import (
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

func linkMethodsToClasses(classes []symodels.ClassInfo, methods []symodels.MethodInfo) ([]symodels.ClassInfo, []symodels.MethodInfo) {
	for i := range classes {
		classes[i].Methods = nil
	}
	for mi := range methods {
		if methods[mi].MethodType == string(symodels.MethodTypeGlobal) || methods[mi].Name == symodels.GlobalCodeName {
			continue
		}
		mStart := methods[mi].Start
		mEnd := methods[mi].End
		if mStart == 0 || mEnd == 0 {
			continue
		}
		bestIdx := -1
		minLen := -1
		for ci := range classes {
			cStart := classes[ci].Start
			cEnd := classes[ci].End
			if mStart >= cStart && mEnd <= cEnd {
				l := cEnd - cStart
				if minLen == -1 || l < minLen {
					minLen = l
					bestIdx = ci
				}
			}
		}
		if bestIdx >= 0 {
			className := classes[bestIdx].Name
			if className != "" {
				methods[mi].Class = className
				if methods[mi].FullName == "" {
					methods[mi].FullName = langutils.NormalizeFullName(className, methods[mi].Name)
				}
			}
			classes[bestIdx].Methods = append(classes[bestIdx].Methods, methods[mi])
		}
	}
	return classes, methods
}
