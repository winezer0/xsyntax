package analysis

import "github.com/winezer0/xsyntax/symodels"

func SupportedLanguages() []symodels.LanguageType {
	return []symodels.LanguageType{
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
