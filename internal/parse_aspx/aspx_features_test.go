package parse_aspx

import (
	"testing"
)

func TestASPXFeatures(t *testing.T) {
	src := []byte(`
<%@ Page Language="C#" Inherits="MyPage" MasterPageFile="~/Site.master" CodeBehind="MyPage.aspx.cs" %>
<%@ Import Namespace="System.IO" %>

<script runat="server">
    private int myField;
    public string MyProperty { get; set; }

    protected void Page_Load(object sender, EventArgs e) {
        if (!IsPostBack) {
            LoadData();
        }
    }

    private void LoadData() {
        Response.Write("Data Loaded");
    }
</script>

<html>
<body>
    <%-- Comment --%>
    <% int x = 10; %>
    <div>
        Result: <%= x * 2 %>
        Data: <%# Eval("Name") %>
    </div>
</body>
</html>
`)

	p, err := NewASPXLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	result, err := p.ParseContent("test.aspx", src)
	if err != nil {
		t.Fatalf("ParseContent failed: %v", err)
	}

	// 1. Verify Dependencies (Inherits, Master, Language)
	foundInherits := false
	foundMaster := false
	foundLanguage := false
	foundCodeBehind := false
	for _, dep := range result.DependInfos {
		if dep.Type == "inherit" && dep.Identifier == "MyPage" {
			foundInherits = true
		}
		if dep.Type == "master" && dep.Identifier == "~/Site.master" {
			foundMaster = true
		}
		if dep.Type == "language" && dep.Identifier == "C#" {
			foundLanguage = true
		}
		if dep.Type == "codeBehind" && dep.Identifier == "MyPage.aspx.cs" {
			foundCodeBehind = true
		}
	}
	if !foundInherits {
		t.Errorf("Expected Inherits MyPage")
	}
	if !foundMaster {
		t.Errorf("Expected Master ~/Site.master")
	}
	if !foundLanguage {
		t.Errorf("Expected Language C#")
	}
	if !foundCodeBehind {
		t.Errorf("Expected CodeBehind MyPage.aspx.cs")
	}

	// 2. Verify Script Block (runat="server")
	foundScript := false
	for _, m := range result.MethodInfos {
		if m.Name == "script_block_1" {
			foundScript = true
			break
		}
	}
	if !foundScript {
		t.Errorf("Script block with Page_Load not found")
	}

	// 3. Verify Code Render Blocks (<% ... %>)
	foundCode := false
	for _, m := range result.MethodInfos {
		if m.Name == "code_block_1" {
			foundCode = true
			break
		}
	}
	if !foundCode {
		t.Errorf("Code block 'int x = 10;' not found")
	}

	// 4. Verify Expression (<%= ... %>)
	foundExpr := false
	for _, m := range result.MethodInfos {
		if m.Name == "expr_1" {
			foundExpr = true
			break
		}
	}
	if !foundExpr {
		t.Errorf("Expression 'x * 2' not found")
	}

	foundClass := false
	for _, c := range result.ClassInfos {
		if c.Name == "MyPage" {
			foundClass = true
		}
	}
	if !foundClass {
		t.Errorf("Expected class MyPage not found")
	}

	foundField := false
	foundProperty := false
	for _, v := range result.VariableInfos {
		if v.Name == "myField" {
			foundField = true
		}
		if v.Name == "MyProperty" {
			foundProperty = true
		}
	}
	if !foundField {
		t.Errorf("Expected field myField not found")
	}
	if !foundProperty {
		t.Errorf("Expected property MyProperty not found")
	}
}
