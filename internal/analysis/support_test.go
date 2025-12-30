package analysis

import (
	"testing"

	"github.com/winezer0/xsyntax/models"
)

func TestSupportedLanguagesContainsAll(t *testing.T) {
	langs := SupportedLanguages()
	want := map[models.LanguageType]bool{
		models.PHP: true, models.Java: true, models.Go: true, models.CSharp: true,
		models.ASPX: true, models.ASP: true, models.JavaScript: true, models.TypeScript: true, models.Python: true,
	}
	if len(langs) != len(want) {
		t.Fatalf("unexpected languages count: %d", len(langs))
	}
	for _, l := range langs {
		if !want[l] {
			t.Fatalf("unexpected language: %s", l)
		}
	}
}
