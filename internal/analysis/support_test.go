package analysis

import (
	"testing"

	"github.com/winezer0/xsyntax/symodels"
)

func TestSupportedLanguagesContainsAll(t *testing.T) {
	langs := SupportedLanguages()
	want := map[symodels.LanguageType]bool{
		symodels.PHP: true, symodels.Java: true, symodels.Go: true, symodels.CSharp: true,
		symodels.ASPX: true, symodels.ASP: true, symodels.JavaScript: true, symodels.TypeScript: true, symodels.Python: true,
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
