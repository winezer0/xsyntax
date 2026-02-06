package parse_js

import "github.com/winezer0/xsyntax/symodels"

// Internal struct to hold call info before assignment
type callInfo struct {
	Data  symodels.CalleeInfo
	Start int
	End   int
}
