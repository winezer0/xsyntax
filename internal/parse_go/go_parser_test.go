package parse_go

import (
	"github.com/winezer0/xsyntax/symodels"
	"testing"
)

// TestGoParser 基础测试：函数与调用解析
func TestGoParser(t *testing.T) {
	src := []byte(`package a
import "fmt"
type S struct{}
func (S) M(x int) { fmt.Println(x) }
func F() { M := func(){}; M() }
func Add(a, b int) int { return a + b }
`)
	p, err := NewGoLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	r, err := p.ParseContent("test.go", src)
	if err != nil {
		t.Fatalf("parse err: %v", err)
	}
	if len(r.MethodInfos) == 0 {
		t.Fatalf("no methods parsed")
	}
	if len(r.ClassInfos) == 0 {
		t.Fatalf("no classes parsed")
	}
	foundStruct := false
	for _, c := range r.ClassInfos {
		if c.Name == "S" {
			foundStruct = true
			if c.Pkg != "a" {
				t.Fatalf("expected class pkg a, got %v", c.Pkg)
			}
		}
	}
	if !foundStruct {
		t.Fatalf("struct S not found")
	}
	foundPackage := false
	foundImport := false
	for _, dep := range r.DependInfos {
		if dep.Type == "package" && dep.Identifier == "a" {
			foundPackage = true
		}
		if dep.Type == "import" && dep.Identifier == "fmt" {
			foundImport = true
		}
	}
	if !foundPackage {
		t.Fatalf("expected package a")
	}
	if !foundImport {
		t.Fatalf("expected import fmt")
	}
	addCount := 0
	var addMethod *symodels.MethodInfo
	for i := range r.MethodInfos {
		if r.MethodInfos[i].Name == "Add" {
			addCount++
			if addMethod == nil {
				addMethod = &r.MethodInfos[i]
			}
		}
	}
	if addCount != 1 {
		t.Fatalf("expected 1 Add method, got %d", addCount)
	}
	if addMethod == nil {
		t.Fatalf("Add method not found")
	}
	if len(addMethod.Params) != 2 {
		t.Fatalf("expected 2 params for Add, got %d", len(addMethod.Params))
	}
	if addMethod.Params[0].Name != "a" || addMethod.Params[1].Name != "b" {
		t.Fatalf("expected params a,b got %v,%v", addMethod.Params[0].Name, addMethod.Params[1].Name)
	}
	if addMethod.Params[0].Type != "int" || addMethod.Params[1].Type != "int" {
		t.Fatalf("expected param types int,int got %v,%v", addMethod.Params[0].Type, addMethod.Params[1].Type)
	}
	if len(addMethod.Returns) != 1 {
		t.Fatalf("expected 1 return for Add, got %d", len(addMethod.Returns))
	}
	if addMethod.Returns[0].Type != "int" {
		t.Fatalf("expected return type int, got %v", addMethod.Returns[0].Type)
	}
}
