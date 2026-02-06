package parse_aspx

import "testing"

func TestASPXSyntaxParserBlocks(t *testing.T) {
	src := []byte(`
<%@ Page Language="C#" %>
<html>
<body>
<% int x = 1; %>
</body>
</html>
`)
	p, err := NewASPXLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	r, err := p.ParseContent("page.parse_aspx", src)
	if err != nil {
		t.Fatalf("parse err: %v", err)
	}
	if len(r.MethodInfos) == 0 {
		t.Fatalf("expected code blocks parsed")
	}
	foundBlock := false
	for _, m := range r.MethodInfos {
		if m.Name == "code_block_1" {
			foundBlock = true
			break
		}
	}
	if !foundBlock {
		t.Fatalf("expected code block in strict mode")
	}
}

func TestASPXInlineBlockCallLine(t *testing.T) {
	src := []byte(`
<%@ Page Language="C#" %>
<html>
<body>
    <%
       Response.Write("Hello World");
    %>
    <script runat="server">
       void Page_Load(object sender, EventArgs e) {
       }
    </script>
</body>
</html>
`)
	p, err := NewASPXLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	r, err := p.ParseContent("page.parse_aspx", src)
	if err != nil {
		t.Fatalf("parse err: %v", err)
	}
	blockIndex := -1
	for i, m := range r.MethodInfos {
		if m.Name == "code_block_1" {
			blockIndex = i
			break
		}
	}
	if blockIndex < 0 {
		t.Fatalf("code_block_1 not found")
	}
	calls := r.MethodInfos[blockIndex].CalledMethods
	if len(calls) != 1 {
		t.Fatalf("expected 1 call in code_block_1, got %d", len(calls))
	}
	foundLine6 := false
	foundRelative := false
	foundAbsolute := false
	for _, c := range calls {
		if c.StartLine == 8 {
			t.Fatalf("unexpected call line 8 in code_block_1")
		}
		if c.FuncName == "Write" && c.Receiver == "Response" && c.StartLine == 6 {
			foundLine6 = true
			if c.RelativeStartLine == 1 && c.RelativeEndLine == 1 {
				foundRelative = true
			}
			if c.AbsoluteStartLine == 6 && c.AbsoluteEndLine == 6 {
				foundAbsolute = true
			}
		}
	}
	if !foundLine6 {
		t.Fatalf("expected Write call at line 6")
	}
	if !foundRelative {
		t.Fatalf("expected relative line 1 in code_block_1")
	}
	if !foundAbsolute {
		t.Fatalf("expected absolute line 6 in code_block_1")
	}
}

func TestASPXScriptBlockCallLine(t *testing.T) {
	src := []byte(`
<%@ Page Language="C#" %>
<html>
<body>
    <script runat="server">
        void Page_Load(object sender, EventArgs e) {
            Response.Write("Hello");
        }
    </script>
</body>
</html>
`)
	p, err := NewASPXLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	r, err := p.ParseContent("page.parse_aspx", src)
	if err != nil {
		t.Fatalf("parse err: %v", err)
	}
	foundCall := false
	for _, cls := range r.ClassInfos {
		if cls.Name != "AspxPage" {
			continue
		}
		for _, m := range cls.Methods {
			if m.Name != "Page_Load" {
				continue
			}
			for _, c := range m.CalledMethods {
				if c.FuncName == "Write" && c.Receiver == "Response" {
					if c.StartLine != 7 || c.EndLine != 7 {
						t.Fatalf("expected Write call at line 7, got %d-%d", c.StartLine, c.EndLine)
					}
					if c.RelativeStartLine != 3 || c.RelativeEndLine != 3 {
						t.Fatalf("expected relative line 3, got %d-%d", c.RelativeStartLine, c.RelativeEndLine)
					}
					if c.AbsoluteStartLine != 7 || c.AbsoluteEndLine != 7 {
						t.Fatalf("expected absolute line 7, got %d-%d", c.AbsoluteStartLine, c.AbsoluteEndLine)
					}
					foundCall = true
				}
			}
		}
	}
	if !foundCall {
		t.Fatalf("expected Write call in Page_Load")
	}
}

func TestASPXFileExtensions(t *testing.T) {
	p, err := NewASPXLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	exts := p.GetFileExtensions()
	need := []string{".aspx", ".ascx", ".asmx", ".ashx", ".cshtml", ".soap"}
	set := make(map[string]struct{})
	for _, ext := range exts {
		set[ext] = struct{}{}
	}
	for _, ext := range need {
		if _, ok := set[ext]; !ok {
			t.Fatalf("missing extension: %s", ext)
		}
	}
}
