<html>
<head><title>Test ASP</title></head>
<body>
    <h1>Welcome</h1>
    <%
    ' This is a comment
    Dim name
    name = Request.QueryString("name")
    
    If name <> "" Then
        Response.Write("Hello, " & name)
    Else
        Response.Write("Hello, Stranger")
    End If
    %>
    <script runat="server">
    Function GetDate()
        GetDate = Now()
    End Function
    </script>
    <p>Current time: <%= GetDate() %></p>
</body>
</html>
