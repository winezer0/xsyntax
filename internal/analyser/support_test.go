package analyser

import "testing"

func TestSupportedLanguagesContainsAll(t *testing.T) {
	langs := SupportedLanguages()
	want := map[LanguageType]bool{
		PHP: true, Java: true, Go: true, CSharp: true,
		ASPX: true, ASP: true, JavaScript: true, TypeScript: true, Python: true,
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
