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

func TestNormalizeCallNameBuiltinConfig(t *testing.T) {
	SetBuiltinCalls(symodels.JavaScript, []string{"log"})
	recv, fname, kind := NormalizeCallName("console.log", symodels.JavaScript)
	if recv != "console" {
		t.Errorf("NormalizeCallName() receiver = %v, want %v", recv, "console")
	}
	if fname != "log" {
		t.Errorf("NormalizeCallName() func = %v, want %v", fname, "log")
	}
	if kind != string(symodels.CallKindBuiltin) {
		t.Errorf("NormalizeCallName() kind = %v, want %v", kind, string(symodels.CallKindBuiltin))
	}
}

func TestNormalizeCallNameConfigurableBuiltins(t *testing.T) {
	origGo := map[string]bool{}
	for k := range builtinRegistry[symodels.Go] {
		origGo[k] = true
	}
	origPy := map[string]bool{}
	for k := range builtinRegistry[symodels.Python] {
		origPy[k] = true
	}
	var goKeys []string
	for k := range origGo {
		goKeys = append(goKeys, k)
	}
	var pyKeys []string
	for k := range origPy {
		pyKeys = append(pyKeys, k)
	}
	defer func() {
		SetBuiltinCalls(symodels.Go, goKeys)
		SetBuiltinCalls(symodels.Python, pyKeys)
	}()

	SetBuiltinCalls(symodels.Go, []string{"custom_builtin"})
	SetBuiltinCalls(symodels.Python, []string{"custom_py_builtin"})

	tests := []struct {
		name         string
		full         string
		lang         symodels.LangType
		wantReceiver string
		wantFunc     string
		wantKind     string
	}{
		{
			name:         "Go Custom Builtin",
			full:         "custom_builtin",
			lang:         symodels.Go,
			wantReceiver: "",
			wantFunc:     "custom_builtin",
			wantKind:     string(symodels.CallKindBuiltin),
		},
		{
			name:         "Python Custom Builtin",
			full:         "custom_py_builtin",
			lang:         symodels.Python,
			wantReceiver: "",
			wantFunc:     "custom_py_builtin",
			wantKind:     string(symodels.CallKindBuiltin),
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

func TestGenerateClassID(t *testing.T) {
	path := "test.go"
	got := symodels.GenClassID(path, "MyClass", 12)
	want := "2be5ee52_class_MyClass_12"
	if got != want {
		t.Errorf("GenerateClassID() = %v, want %v", got, want)
	}
}

func TestGenerateMethodID(t *testing.T) {
	path := "test.go"
	got := symodels.GenMethodID(path, "DoWork", 7)
	want := "2be5ee52_method_DoWork_7"
	if got != want {
		t.Errorf("GenerateMethodID() = %v, want %v", got, want)
	}
}

func TestUpdateMethodModifiers(t *testing.T) {
	modifiers := []string{
		string(symodels.ModifierStatic),
		string(symodels.ModifierPublic),
		string(symodels.ModifierFinal),
	}
	methodInfo := symodels.MethodInfo{}
	methodInfo.UpdateMethodModifiers(modifiers)
	if !methodInfo.IsStatic {
		t.Errorf("UpdateMethodModifiers() IsStatic = false, want true")
	}
	if !methodInfo.IsPublic {
		t.Errorf("UpdateMethodModifiers() IsPublic = false, want true")
	}
	if !methodInfo.IsFinal {
		t.Errorf("UpdateMethodModifiers() IsFinal = false, want true")
	}
	if methodInfo.IsPrivate {
		t.Errorf("UpdateMethodModifiers() IsPrivate = true, want false")
	}
}

func TestNormalizeFullName(t *testing.T) {
	got := NormalizeFullName("MyClass", "DoWork")
	want := "MyClass.DoWork"
	if got != want {
		t.Errorf("NormalizeFullName() = %v, want %v", got, want)
	}
	if NormalizeFullName("", "DoWork") != "" {
		t.Errorf("NormalizeFullName() empty class should return empty")
	}
	if NormalizeFullName("MyClass", "") != "" {
		t.Errorf("NormalizeFullName() empty method should return empty")
	}
}
