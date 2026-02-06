package parse_asp

import (
	"testing"
	"github.com/winezer0/xsyntax/symodels"
)

func TestASPOptimizations(t *testing.T) {
	src := []byte(`
<%
' Class Definition
Class User
    Private m_Name
    Public Age

    Private Sub Class_Initialize()
        m_Name = "Unknown"
    End Sub

    Public Property Get Name
        Name = m_Name
    End Property

    Public Property Let Name(v)
        m_Name = v
    End Property
End Class

' Global Variables
Dim globalVar, anotherVar
Const MAX_USERS = 100

' Function using Class
Function CreateUser()
    Dim u
    Set u = New User
    u.Name = "Test"
    Set CreateUser = u
End Function

' Global Call
Log "Start"
%>
`)

	p, err := NewASPVBLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	result, err := p.ParseContent("optimization_test.asp", src)
	if err != nil {
		t.Fatalf("ParseContent failed: %v", err)
	}

	// 1. Verify Classes
	if len(result.ClassInfos) != 1 {
		t.Errorf("Expected 1 class, got %d", len(result.ClassInfos))
	} else {
		cls := result.ClassInfos[0]
		if cls[string(symodels.ClassName)] != "User" {
			t.Errorf("Expected class name User, got %v", cls[string(symodels.ClassName)])
		}
	}

	// 2. Verify Global Variables
	foundGlobalVar := false
	foundMaxUsers := false
	for _, v := range result.VariableInfos {
		if v[string(symodels.VarName)] == "globalVar" { foundGlobalVar = true }
		if v[string(symodels.VarName)] == "MAX_USERS" { foundMaxUsers = true }
	}
	if !foundGlobalVar { t.Errorf("Global variable globalVar not found") }
	if !foundMaxUsers { t.Errorf("Constant MAX_USERS not found") }

	// 3. Verify Methods inside Class (if we decide to parse them, currently parseVBFunctionsAndScope might catch them as global methods or we need to link them to class)
	// For now, let's just ensure the global function is found
	foundCreateUser := false
	for _, m := range result.MethodInfos {
		if m[string(symodels.MethodName)] == "CreateUser" {
			foundCreateUser = true
			break
		}
	}
	if !foundCreateUser { t.Errorf("Function CreateUser not found") }
}
