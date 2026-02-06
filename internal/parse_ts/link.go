package parse_ts

import (
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

func linkMethodsToClasses(classes []symodels.ClassInfo, methods []symodels.MethodInfo) ([]symodels.ClassInfo, []symodels.MethodInfo) {
	for i := range methods {
		if methods[i].MethodType == string(symodels.MethodTypeGlobal) || methods[i].Name == symodels.GlobalCodeName {
			continue
		}
		mStart := methods[i].Start
		bestIndex := -1
		maxStart := -1

		for j := range classes {
			cStart := classes[j].Start
			cEnd := classes[j].End

			if cStart <= mStart && cEnd >= mStart {
				if cStart > maxStart {
					maxStart = cStart
					bestIndex = j
				}
			}
		}

		if bestIndex >= 0 {
			className := classes[bestIndex].Name
			if className != "" {
				methods[i].Class = className
				methods[i].FullName = langutils.NormalizeFullName(className, methods[i].Name)
				if methods[i].MethodType == "" {
					methods[i].MethodType = string(symodels.MethodTypeClass)
				}
			}
			classes[bestIndex].Methods = append(classes[bestIndex].Methods, methods[i])
		}
	}
	return classes, methods
}
