<%@ Page Language="VB" Inherits="MyBasePage" MasterPageFile="~/Master.master" CodeBehind="test2.aspx.vb" %>
<%@ Import Namespace="System.Text" %>
<%-- This is a comment --%>
<div>
    <h1><%= "Title" %></h1>
    <%# Eval("Name") %>
    <%
       Dim x = 10
       Dim total = 0
       If x > 5 Then
           Response.Write("Big")
           total = total + 1
       End If
    %>
    <script runat="server">
        Dim counter As Integer = 0
        Shared Max As Integer = 3

        Shared Sub New()
            Max = 6
        End Sub

        Function BuildTitle(name As String) As String
            If name Is Nothing Then
                Return "Title"
            End If
            Return name.ToUpper()
        End Function

        Sub Page_Load(sender As Object, e As EventArgs)
            counter = counter + 1
            Response.Write(BuildTitle("Page"))
        End Sub
    </script>
</div>
