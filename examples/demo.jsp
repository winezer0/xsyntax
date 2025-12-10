<%@ page language="java" contentType="text/html; charset=UTF-8" pageEncoding="UTF-8"%>
<%@ page import="java.util.List" %>
<%@ page import="java.util.ArrayList" %>
<%@ page import="com.example.model.Product" %>
<%@ page import="com.example.service.ProductService" %>
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>产品列表</title>
    <style>
        body {
            font-family: Arial, sans-serif;
            margin: 0;
            padding: 20px;
        }
        .container {
            max-width: 1200px;
            margin: 0 auto;
        }
        .product-list {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 20px;
        }
        .product-card {
            border: 1px solid #ddd;
            border-radius: 8px;
            padding: 15px;
            box-shadow: 0 2px 4px rgba(0,0,0,0.1);
        }
        .product-title {
            font-size: 18px;
            font-weight: bold;
            margin-bottom: 10px;
        }
        .product-price {
            color: #e44d26;
            font-weight: bold;
            font-size: 16px;
        }
        .product-description {
            color: #666;
            margin: 10px 0;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>产品列表</h1>
        
        <%
            // 获取产品服务
            ProductService productService = new ProductService();
            
            // 获取产品列表
            List<Product> products = productService.getAllProducts();
            
            // 如果没有产品
            if (products == null || products.isEmpty()) {
        %>
            <p>暂无产品</p>
        <%
            } else {
        %>
            <div class="product-list">
            <%
                // 遍历产品列表
                for (Product product : products) {
            %>
                <div class="product-card">
                    <div class="product-title"><%= product.getName() %></div>
                    <div class="product-price">¥<%= String.format("%.2f", product.getPrice()) %></div>
                    <div class="product-description"><%= product.getDescription() %></div>
                    <button onclick="addToCart(<%= product.getId() %>)">加入购物车</button>
                </div>
            <%
                }
            %>
            </div>
        <%
            }
        %>
    </div>
    
    <script>
        function addToCart(productId) {
            // 发送AJAX请求添加商品到购物车
            var xhr = new XMLHttpRequest();
            xhr.open("POST", "addToCart.jsp", true);
            xhr.setRequestHeader("Content-Type", "application/x-www-form-urlencoded");
            xhr.onreadystatechange = function() {
                if (xhr.readyState === 4 && xhr.status === 200) {
                    alert("商品已添加到购物车");
                }
            };
            xhr.send("productId=" + productId);
        }
    </script>
</body>
</html>