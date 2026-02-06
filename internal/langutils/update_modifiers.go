package langutils

import "github.com/winezer0/xsyntax/symodels"

func UpdateMethodModifiers(modifiers []string, methodInfo *symodels.MethodInfo) *symodels.MethodInfo {
	for _, modifier := range modifiers {
		if modifier == string(symodels.ModifierStatic) {
			methodInfo.IsStatic = true
		} else if modifier == string(symodels.ModifierAbstract) {
			methodInfo.IsAbstract = true
		} else if modifier == string(symodels.ModifierPublic) {
			methodInfo.IsPublic = true
		} else if modifier == string(symodels.ModifierProtected) {
			methodInfo.IsProtected = true
		} else if modifier == string(symodels.ModifierPrivate) {
			methodInfo.IsPrivate = true
		} else if modifier == string(symodels.ModifierFinal) {
			methodInfo.IsFinal = true
		}
	}
	return methodInfo
}
