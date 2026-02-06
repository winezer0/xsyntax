package parse_csharp

import (
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

func (p *CSharpLanguageParser) linkMethodsToClasses(classes []symodels.ClassInfo, methods []symodels.MethodInfo) ([]symodels.ClassInfo, []symodels.MethodInfo) {
	for mi := range methods {
		mStart := methods[mi].Start
		mEnd := methods[mi].End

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
				methods[mi].FullName = langutils.NormalizeFullName(className, methods[mi].Name)
			}
			classes[bestIdx].Methods = append(classes[bestIdx].Methods, methods[mi])
		}
	}
	return classes, methods
}

func (p *CSharpLanguageParser) linkCallsToMethods(methods []symodels.MethodInfo, calls []tempCallInfo) []symodels.MethodInfo {
	for i := range calls {
		bestIdx := -1
		minLen := -1
		for mi := range methods {
			mStart := methods[mi].Start
			mEnd := methods[mi].End
			if calls[i].Start >= mStart && calls[i].End <= mEnd {
				l := mEnd - mStart
				if minLen == -1 || l < minLen {
					minLen = l
					bestIdx = mi
				}
			}
		}
		if bestIdx >= 0 {
			methods[bestIdx].CalledMethods = append(methods[bestIdx].CalledMethods, calls[i].Info)
		}
	}
	return methods
}
