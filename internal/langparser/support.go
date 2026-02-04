package langparser

import "github.com/winezer0/xsyntax/symodels"

func SupportedLanguages() []symodels.LangType {
	return []symodels.LangType{
		symodels.PHP,
		symodels.Java,
		symodels.Go,
		symodels.CSharp,
		symodels.ASPX,
		symodels.ASP,
		symodels.JavaScript,
		symodels.TypeScript,
		symodels.Python,
	}
}
