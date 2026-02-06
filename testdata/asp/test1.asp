<%
Dim x, y
x = 10
y = 20
Dim globalFlag
globalFlag = True
Function Add(a, b)
    Add = a + b
End Function

Sub PrintHello()
    Response.Write("Hello")
End Sub

Class Greeter
    Public Name
    Public Function SayHello()
        SayHello = "Hello, " & Name
    End Function
End Class

Dim g
Set g = New Greeter
g.Name = "User"
If globalFlag Then
    Response.Write(g.SayHello())
End If

Dim fso
Set fso = Server.CreateObject("Scripting.FileSystemObject")

Call PrintHello()
%>
