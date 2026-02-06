package parse_aspx

import "github.com/winezer0/xsyntax/symodels"

func offsetVariableInfo(info symodels.VariableInfo, offset int) symodels.VariableInfo {
	info.Start = applyLineOffset(info.Start, offset)
	info.End = applyLineOffset(info.End, offset)
	return info
}
