package langutils

import (
	"testing"

	"github.com/winezer0/xsyntax/symodels"
)

func TestNormalizeCallName(t *testing.T) {
	tests := []struct {
		name         string
		full         string
		lang         symodels.LangType
		wantReceiver string
		wantFunc     string
		wantKind     string
	}{
		{
			name:         "Empty string",
			full:         "",
			lang:         symodels.Go,
			wantReceiver: "",
			wantFunc:     "",
			wantKind:     string(symodels.CallKindLocal),
		},
		{
			name:         "Go Local function",
			full:         "myFunc",
			lang:         symodels.Go,
			wantReceiver: "",
			wantFunc:     "myFunc",
			wantKind:     string(symodels.CallKindLocal),
		},
		{
			name:         "Go Builtin function",
			full:         "len",
			lang:         symodels.Go,
			wantReceiver: "",
			wantFunc:     "len",
			wantKind:     string(symodels.CallKindBuiltin),
		},
		{
			name:         "Go External function (package)",
			full:         "fmt.Println",
			lang:         symodels.Go,
			wantReceiver: "fmt",
			wantFunc:     "Println",
			wantKind:     string(symodels.CallKindExternal),
		},
		{
			name:         "Go Method call",
			full:         "obj.Method",
			lang:         symodels.Go,
			wantReceiver: "obj",
			wantFunc:     "Method",
			wantKind:     string(symodels.CallKindExternal),
		},
		{
			name:         "Python Local function",
			full:         "my_func",
			lang:         symodels.Python,
			wantReceiver: "",
			wantFunc:     "my_func",
			wantKind:     string(symodels.CallKindLocal),
		},
		{
			name:         "Python Builtin function",
			full:         "print",
			lang:         symodels.Python,
			wantReceiver: "",
			wantFunc:     "print",
			wantKind:     string(symodels.CallKindBuiltin),
		},
		{
			name:         "Python Method call",
			full:         "obj.method",
			lang:         symodels.Python,
			wantReceiver: "obj",
			wantFunc:     "method",
			wantKind:     string(symodels.CallKindExternal),
		},
		{
			name:         "Java Method call",
			full:         "obj.method",
			lang:         symodels.Java,
			wantReceiver: "obj",
			wantFunc:     "method",
			wantKind:     string(symodels.CallKindExternal),
		},
		{
			name:         "Java Local call",
			full:         "method",
			lang:         symodels.Java,
			wantReceiver: "",
			wantFunc:     "method",
			wantKind:     string(symodels.CallKindLocal),
		},
		{
			name:         "PHP Method call",
			full:         "Class.method",
			lang:         symodels.PHP,
			wantReceiver: "Class",
			wantFunc:     "method",
			wantKind:     string(symodels.CallKindExternal),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotReceiver, gotFunc, gotKind := NormalizeCallName(tt.full, tt.lang)
			if gotReceiver != tt.wantReceiver {
				t.Errorf("NormalizeCallName() receiver = %v, want %v", gotReceiver, tt.wantReceiver)
			}
			if gotFunc != tt.wantFunc {
				t.Errorf("NormalizeCallName() func = %v, want %v", gotFunc, tt.wantFunc)
			}
			if gotKind != tt.wantKind {
				t.Errorf("NormalizeCallName() kind = %v, want %v", gotKind, tt.wantKind)
			}
		})
	}
}
