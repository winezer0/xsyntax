<%@ Page Language="VB" Inherits="MyBasePage" MasterPageFile="~/Master.master" %>
<%-- This is a comment --%>
<div>
    <h1><%= "Title" %></h1>
    <%# Eval("Name") %>
    <%
       Dim x = 10
       If x > 5 Then
           Response.Write("Big")
       End If
    %>
</div>
