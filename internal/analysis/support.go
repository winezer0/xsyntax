package analysis

import "github.com/winezer0/xsyntax/models"

func SupportedLanguages() []models.LanguageType {
	return []models.LanguageType{
		models.PHP,
		models.Java,
		models.Go,
		models.CSharp,
		models.ASPX,
		models.ASP,
		models.JavaScript,
		models.TypeScript,
		models.Python,
	}
}
