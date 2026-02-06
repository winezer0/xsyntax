<%@ Page Language="C#" CodeBehind="test1.aspx.cs" %>
<%@ Import Namespace="System.IO" %>
<html>
<head><title>Test 1</title></head>
<body>
    <%
       int localValue = 1;
       if (localValue > 0) {
           Response.Write("Ready");
       }
       Response.Write("Hello World");
    %>
    <script runat="server">
       int counter = 0;
       static int Max = 5;

       static AspxPage() {
           Max = 10;
       }

       string FormatTitle(string title) {
           if (title == null) {
               return "Title";
           }
           return title.ToUpper();
       }

       void Page_Load(object sender, EventArgs e) {
           counter++;
           Response.Write(FormatTitle("Page"));
       }
    </script>
</body>
</html>
