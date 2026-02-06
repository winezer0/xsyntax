<html>
<head><title>Test ASP</title></head>
<body>
    <h1>Welcome</h1>
    <%
    ' This is a comment
    Dim name
    name = Request.QueryString("name")
    Dim total
    total = 0
    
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

    Class Logger
        Public Function WriteLine(message)
            WriteLine = message
        End Function
    End Class

    Dim logger
    Set logger = New Logger
    total = total + 1
    </script>
    <p>Current time: <%= GetDate() %></p>
    <p><%= logger.WriteLine("Ready") %></p>
</body>
</html>
