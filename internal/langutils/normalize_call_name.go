package langutils

import (
	"github.com/winezer0/xsyntax/symodels"
	"strings"
)

// NormalizeCallName 对多语言的函数完整调用名进行标准化解析与分类
// full: 完整的函数调用名字符串（如"obj.func"、"len"、"pkg.Method"）
// lang: 函数调用对应的编程语言类型，由symodels.LangType指定
// receiver: 解析后的调用接收者（句点前内容，无则为空，如"obj"、"pkg"）
// funcName: 解析后的纯函数名（句点后内容，无句点则为原字符串，如"func"、"len"）
// kind: 函数调用的类型分类，分为三类：
//
//	"builtin" - 语言内置函数调用（如Go的make、Python的print）
//	"external" - 带接收者的外部函数调用（如对象方法、包级函数）
//	"local" - 无接收者的本地函数调用，空输入也默认返回此类型
func NormalizeCallName(full string, lang symodels.LangType) (receiver string, funcName string, kind string) {
	s := strings.TrimSpace(full)
	if s == "" {
		return "", "", string(symodels.CallKindLocal)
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
			kind = string(symodels.CallKindBuiltin)
		} else if receiver != "" {
			kind = string(symodels.CallKindExternal)
		} else {
			kind = string(symodels.CallKindLocal)
		}
	case symodels.Python:
		if builtinPy[funcName] {
			kind = string(symodels.CallKindBuiltin)
		} else if receiver != "" {
			kind = string(symodels.CallKindExternal)
		} else {
			kind = string(symodels.CallKindLocal)
		}
	case symodels.JavaScript, symodels.TypeScript, symodels.Java, symodels.CSharp, symodels.PHP:
		if receiver != "" {
			kind = string(symodels.CallKindExternal)
		} else {
			kind = string(symodels.CallKindLocal)
		}
	default:
		if receiver != "" {
			kind = string(symodels.CallKindExternal)
		} else {
			kind = string(symodels.CallKindLocal)
		}
	}
	return
}
