<%@ Page Language="C#" %>
<html>
<head><title>Test 1</title></head>
<body>
    <%
       Response.Write("Hello World");
    %>
    <script runat="server">
       void Page_Load(object sender, EventArgs e) {
           // Do something
       }
    </script>
</body>
</html>
