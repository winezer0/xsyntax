package parse_go_test

import (
	parsego "github.com/winezer0/xsyntax/internal/parse_go"
	"github.com/winezer0/xsyntax/mapper"
	"strings"
	"testing"

	"github.com/winezer0/xsyntax/symodels"
)

// TestGoCrossFileReferences 跨文件引用测试
func TestGoCrossFileReferences(t *testing.T) {
	a := []byte(`package demo
type S struct{}
func (S) Helper() {}
`)
	b := []byte(`package demo
func Do() {
    var s S
    s.Helper()
}
`)
	pa, err := parsego.NewGoLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	ra, err := pa.ParseContent("a.go", a)
	if err != nil {
		t.Fatalf("parse a err: %v", err)
	}
	pb, err := parsego.NewGoLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	rb, err := pb.ParseContent("b.go", b)
	if err != nil {
		t.Fatalf("parse b err: %v", err)
	}

	infos := map[string]*symodels.ParsedInfo{"a.go": ra, "b.go": rb}
	mres := mapper.NewMapper(infos)
	if len(mres.GetMethodsByName("Helper")) == 0 {
		t.Fatalf("expected Helper method present")
	}
	// 验证调用存在
	found := false
	for _, m := range rb.MethodInfos {
		if m.Name == "Do" {
			for _, c := range m.CalledMethods {
				if s := c.Name; s == "Helper" || strings.Contains(s, "Helper") {
					found = true
				}
			}
		}
	}
	if !found {
		t.Fatalf("expected Do to call Helper")
	}
}
