package parse_go

import (
	"github.com/winezer0/xsyntax/internal/langutils"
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
	pa := NewGoLanguageParser()
	ra, err := pa.ParseContent("a.go", a)
	if err != nil {
		t.Fatalf("parse a err: %v", err)
	}
	pb := NewGoLanguageParser()
	rb, err := pb.ParseContent("b.go", b)
	if err != nil {
		t.Fatalf("parse b err: %v", err)
	}

	infos := map[string]*symodels.ParsedInfo{"a.go": ra.ParsedInfo, "b.go": rb.ParsedInfo}
	mb := langutils.NewMapBuilder()
	mres := mb.BuildAllMaps(infos)
	if len(mres.GetMethodsByName("Helper")) == 0 {
		t.Fatalf("expected Helper method present")
	}
	// 验证调用存在
	found := false
	for _, m := range rb.ParsedInfo.MethodInfos {
		if m[string(symodels.MethodName)] == "Do" {
			if calls, ok := m[string(symodels.MethodCalled)].([]map[string]interface{}); ok {
				for _, c := range calls {
					if s, ok := c["name"].(string); ok && (s == "Helper" || strings.Contains(s, "Helper")) {
						found = true
					}
				}
			}
		}
	}
	if !found {
		t.Fatalf("expected Do to call Helper")
	}
}
