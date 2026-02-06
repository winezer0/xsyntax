package parse_aspx

import (
	"github.com/winezer0/xsyntax/symodels"
	"testing"
)

func TestASPXFeatures(t *testing.T) {
	src := []byte(`
<%@ Page Language="C#" Inherits="MyPage" MasterPageFile="~/Site.master" %>
<%@ Import Namespace="System.IO" %>

<script runat="server">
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
	if result.DependInfos[string(symodels.DepsLanguage)] != "C#" {
		t.Errorf("Expected Language C#, got %v", result.DependInfos[string(symodels.DepsLanguage)])
	}
	// Currently ParseContent manually builds deps with only language,
	// so Inherits and Master might be missing if AnalyzeDependentInfos is not used correctly.
	if result.DependInfos[string(symodels.DepsInherits)] != "MyPage" {
		t.Errorf("Expected Inherits MyPage, got %v", result.DependInfos[string(symodels.DepsInherits)])
	}
	if result.DependInfos[string(symodels.DepsMaster)] != "~/Site.master" {
		t.Errorf("Expected Master ~/Site.master, got %v", result.DependInfos[string(symodels.DepsMaster)])
	}

	// 2. Verify Script Block (runat="server")
	foundScript := false
	for _, m := range result.MethodInfos {
		// We expect script blocks to be captured.
		// Current implementation uses extractAspxCodeBlocks which regexes <% ... %>
		// It does NOT seem to capture <script runat="server"> based on my reading.
		if snippet, ok := m[string(symodels.MethodSnippet)].(string); ok {
			if contains(snippet, "Page_Load") {
				foundScript = true
				break
			}
		}
	}
	if !foundScript {
		t.Errorf("Script block with Page_Load not found")
	}

	// 3. Verify Code Render Blocks (<% ... %>)
	foundCode := false
	for _, m := range result.MethodInfos {
		if snippet, ok := m[string(symodels.MethodSnippet)].(string); ok {
			if contains(snippet, "int x = 10;") {
				foundCode = true
				break
			}
		}
	}
	if !foundCode {
		t.Errorf("Code block 'int x = 10;' not found")
	}

	// 4. Verify Expression (<%= ... %>)
	foundExpr := false
	for _, m := range result.MethodInfos {
		if snippet, ok := m[string(symodels.MethodSnippet)].(string); ok {
			if contains(snippet, "x * 2") {
				foundExpr = true
				break
			}
		}
	}
	if !foundExpr {
		t.Errorf("Expression 'x * 2' not found")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && len(substr) > 0 && s[0:len(substr)] == substr ||
		(len(s) > len(substr) && contains(s[1:], substr))
}
