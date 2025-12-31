package analysis

import (
	"strings"

	"github.com/winezer0/xsyntax/symodels"
)

func NormalizeCallName(full string, lang symodels.LanguageType) (receiver string, funcName string, kind string) {
	s := strings.TrimSpace(full)
	if s == "" {
		return "", "", "local"
	}
	// default split by last dot
	if i := strings.LastIndex(s, "."); i >= 0 {
		receiver = s[:i]
		funcName = s[i+1:]
	} else {
		funcName = s
	}
	// builtin lists (minimal heuristics)
	builtinGo := map[string]bool{"len": true, "make": true, "append": true, "cap": true, "copy": true, "delete": true, "complex": true, "real": true, "imag": true, "close": true, "panic": true, "recover": true, "new": true, "string": true, "int": true, "int64": true}
	builtinPy := map[string]bool{"print": true, "len": true, "range": true, "str": true, "int": true, "list": true}
	// classify
	switch lang {
	case symodels.Go:
		if builtinGo[funcName] {
			kind = "builtin"
		} else if receiver != "" {
			kind = "external"
		} else {
			kind = "local"
		}
	case symodels.Python:
		if builtinPy[funcName] {
			kind = "builtin"
		} else if receiver != "" {
			kind = "external"
		} else {
			kind = "local"
		}
	case symodels.JavaScript, symodels.TypeScript, symodels.Java, symodels.CSharp, symodels.PHP:
		if receiver != "" {
			kind = "external"
		} else {
			kind = "local"
		}
	default:
		if receiver != "" {
			kind = "external"
		} else {
			kind = "local"
		}
	}
	return
}
