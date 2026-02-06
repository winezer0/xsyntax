package parse_go

import (
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

func (p *GoLanguageParser) linkCallsToMethods(methods []symodels.MethodInfo, calls []tempCallInfo) {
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

func (p *GoLanguageParser) linkMethodsToClasses(classes []symodels.ClassInfo, methods []symodels.MethodInfo) {
	// Go linking is by name, not nesting
	// We extracted MethodClass from receiver

	classMap := make(map[string]int)
	for i := range classes {
		if classes[i].Name != "" {
			classMap[classes[i].Name] = i
		}
	}

	for i := range methods {
		clsName := methods[i].Class
		if clsIndex, ok := classMap[clsName]; ok && clsName != "" {
			methods[i].FullName = langutils.NormalizeFullName(clsName, methods[i].Name)
			classes[clsIndex].Methods = append(classes[clsIndex].Methods, methods[i])
		}
	}
}
