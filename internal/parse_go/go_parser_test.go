package parse_go

import "testing"

// TestGoParser 基础测试：函数与调用解析
func TestGoParser(t *testing.T) {
	src := []byte(`package a
import "fmt"
type S struct{}
func (S) M(x int) { fmt.Println(x) }
func F() { M := func(){}; M() }
`)
	p := NewGoLanguageParser()
	r, err := p.ParseContent("test.go", src)
	if err != nil {
		t.Fatalf("parse err: %v", err)
	}
	if len(r.ParsedInfo.MethodInfos) == 0 {
		t.Fatalf("no methods parsed")
	}
}
