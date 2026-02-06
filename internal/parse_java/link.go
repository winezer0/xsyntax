package parse_java

import (
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

// linkCallsToMethods associates extracted calls with their containing methods.
// It iterates through all calls and finds the method that encloses the call's range.
func (p *JavaLanguageParser) linkCallsToMethods(methods []symodels.MethodInfo, calls []tempCallInfo) {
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

// linkMethodsToClasses 将提取的方法与其包含的类关联起来。
// 它遍历所有方法并找到包含该方法范围的类。
func (p *JavaLanguageParser) linkMethodsToClasses(classes []symodels.ClassInfo, methods []symodels.MethodInfo) {
	for i := range methods {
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
