package parse_asp

import "testing"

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
		if cls.Name != "User" {
			t.Errorf("Expected class name User, got %v", cls.Name)
		}
	}

	// 2. Verify Global Variables
	foundGlobalVar := false
	foundMaxUsers := false
	for _, v := range result.VariableInfos {
		if v.Name == "globalVar" {
			foundGlobalVar = true
		}
		if v.Name == "MAX_USERS" {
			foundMaxUsers = true
		}
	}
	if !foundGlobalVar {
		t.Errorf("Global variable globalVar not found")
	}
	if !foundMaxUsers {
		t.Errorf("Constant MAX_USERS not found")
	}

	// 3. Verify Methods inside Class (if we decide to parse them, currently parseVBFunctionsAndScope might catch them as global methods or we need to link them to class)
	// For now, let's just ensure the global function is found
	foundCreateUser := false
	for _, m := range result.MethodInfos {
		if m.Name == "CreateUser" {
			foundCreateUser = true
			break
		}
	}
	if !foundCreateUser {
		t.Errorf("Function CreateUser not found")
	}
}

func TestASPPropertyAndCalls(t *testing.T) {
	src := []byte(`
<%
Class User
    Private m_Name

    Public Property Get Name()
        Name = m_Name
    End Property

    Public Property Let Name(v)
        m_Name = v
    End Property
End Class

Sub DoWork()
    Call Log("x")
    Call user.DoTask()
    user.Save()
End Sub
%>
`)
	p, err := NewASPVBLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	result, err := p.ParseContent("property_calls.asp", src)
	if err != nil {
		t.Fatalf("ParseContent failed: %v", err)
	}
	if len(result.ClassInfos) == 0 {
		t.Fatalf("expected class parsed")
	}
	cls := result.ClassInfos[0]
	foundGet := false
	foundLet := false
	for _, m := range cls.Methods {
		if m.Name == "Name" && m.MethodType == "property_get" {
			foundGet = true
		}
		if m.Name == "Name" && m.MethodType == "property_let" {
			foundLet = true
		}
	}
	if !foundGet {
		t.Errorf("expected property get not found")
	}
	if !foundLet {
		t.Errorf("expected property let not found")
	}
	foundDoWork := false
	for _, m := range result.MethodInfos {
		if m.Name == "DoWork" {
			foundDoWork = true
			foundLog := false
			foundDoTask := false
			foundSave := false
			for _, c := range m.CalledMethods {
				if c.Name == "Log" {
					foundLog = true
				}
				if c.Name == "DoTask" && c.Receiver == "user" {
					foundDoTask = true
				}
				if c.Name == "Save" && c.Receiver == "user" {
					foundSave = true
				}
			}
			if !foundLog {
				t.Errorf("expected Log call in DoWork")
			}
			if !foundDoTask {
				t.Errorf("expected member call DoTask in DoWork")
			}
			if !foundSave {
				t.Errorf("expected member call Save in DoWork")
			}
		}
	}
	if !foundDoWork {
		t.Errorf("expected DoWork method not found")
	}
}
