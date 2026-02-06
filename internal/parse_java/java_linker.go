package parse_java

import "github.com/winezer0/xsyntax/symodels"

// linkCallsToMethods associates extracted calls with their containing methods.
// It iterates through all calls and finds the method that encloses the call's range.
func (p *JavaLanguageParser) linkCallsToMethods(methods []map[string]interface{}, calls []tempCallInfo) {
	for _, call := range calls {
		var bestMethod map[string]interface{}
		var maxStart int = -1

		for _, method := range methods {
			mStart := method[string(symodels.MethodStart)].(int)
			mEnd := method[string(symodels.MethodEnd)].(int)

			if mStart <= call.Start && mEnd >= call.End {
				if mStart > maxStart {
					maxStart = mStart
					bestMethod = method
				}
			}
		}

		if bestMethod != nil {
			arr, _ := bestMethod[string(symodels.MethodCalledMethods)].([]map[string]interface{})
			arr = append(arr, call.Data)
			bestMethod[string(symodels.MethodCalledMethods)] = arr
		}
	}
}

// linkMethodsToClasses 将提取的方法与其包含的类关联起来。
// 它遍历所有方法并找到包含该方法范围的类。
func (p *JavaLanguageParser) linkMethodsToClasses(classes []map[string]interface{}, methods []map[string]interface{}) {
	for _, method := range methods {
		mStart := method[string(symodels.MethodStart)].(int)

		var bestClass map[string]interface{}
		var maxStart int = -1

		for _, class := range classes {
			cStart := class[string(symodels.ClassStart)].(int)
			cEnd := class[string(symodels.ClassEnd)].(int)

			if cStart <= mStart && cEnd >= mStart {
				if cStart > maxStart {
					maxStart = cStart
					bestClass = class
				}
			}
		}

		if bestClass != nil {
			// Add method to class
			arr, _ := bestClass[string(symodels.ClassMethods)].([]map[string]interface{})
			arr = append(arr, method)
			bestClass[string(symodels.ClassMethods)] = arr

			// Add class info to method
			method[string(symodels.MethodClass)] = bestClass[string(symodels.ClassName)]
			if className, ok := bestClass[string(symodels.ClassName)].(string); ok && className != "" {
				if mname, ok := method[string(symodels.MethodName)].(string); ok && mname != "" {
					method[string(symodels.MethodFullName)] = className + "." + mname
				}
			}
		}
	}
}
