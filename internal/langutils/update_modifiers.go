package langutils

import "github.com/winezer0/xsyntax/symodels"

func UpdateMethodModifiers(modifiers []string, methodInfo map[string]interface{}) map[string]interface{} {
	for _, modifier := range modifiers {
		if modifier == string(symodels.ModifierStatic) {
			methodInfo[string(symodels.MethodIsStatic)] = true
		} else if modifier == string(symodels.ModifierAbstract) {
			methodInfo[string(symodels.MethodIsAbstract)] = true
		} else if modifier == string(symodels.ModifierPublic) {
			methodInfo[string(symodels.MethodIsPublic)] = true
		} else if modifier == string(symodels.ModifierProtected) {
			methodInfo[string(symodels.MethodIsProtected)] = true
		} else if modifier == string(symodels.ModifierPrivate) {
			methodInfo[string(symodels.MethodIsPrivate)] = true
		} else if modifier == string(symodels.ModifierFinal) {
			methodInfo[string(symodels.MethodIsFinal)] = true
		}
	}
	return methodInfo
}
