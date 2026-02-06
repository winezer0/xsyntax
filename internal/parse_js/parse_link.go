package parse_js

import (
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

func linkCallsToMethods(methods []symodels.MethodInfo, calls []callInfo) {
	// Sort methods by start position to help with nesting checks?
	// They usually come sorted.
	// For each call, find the best matching method.
	// Since methods can be nested, we want the *smallest* range that contains the call.
	// Smallest range usually means the one with the latest Start position that is <= call.Start

	for _, call := range calls {
		bestIndex := -1
		maxStart := -1

		for i := range methods {
			mStart := methods[i].Start
			mEnd := methods[i].End

			if mStart <= call.Start && mEnd >= call.End {
				if mStart > maxStart {
					maxStart = mStart
					bestIndex = i
				}
			}
		}

		if bestIndex >= 0 {
			methods[bestIndex].CalledMethods = append(methods[bestIndex].CalledMethods, call.Data)
		}
	}
}

func linkMethodsToClasses(classes []symodels.ClassInfo, methods []symodels.MethodInfo) {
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
			}
			classes[bestIndex].Methods = append(classes[bestIndex].Methods, methods[i])
		}
	}
}
