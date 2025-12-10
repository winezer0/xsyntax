package com.example.service;

import java.util.List;
import java.util.ArrayList;
import java.util.Date;
import com.example.model.Order;
import com.example.repository.OrderRepository;
import com.example.exception.OrderException;

/**
 * 订单服务类
 * 处理订单相关业务逻辑
 */
public class OrderService {
    private OrderRepository repository;
    private static final double TAX_RATE = 0.13;
    private int maxOrderItems = 100;
    
    /**
     * 构造函数
     * @param repository 订单仓库
     */
    public OrderService(OrderRepository repository) {
        this.repository = repository;
    }
    
    /**
     * 创建新订单
     * @param userId 用户ID
     * @param items 订单项列表
     * @return 创建的订单
     * @throws OrderException 订单异常
     */
    public Order createOrder(long userId, List<OrderItem> items) throws OrderException {
        // 验证订单项数量
        if (items == null || items.isEmpty()) {
            throw new OrderException("订单项不能为空");
        }
        
        if (items.size() > maxOrderItems) {
            throw new OrderException("订单项数量超过限制");
        }
        
        // 创建订单
        Order order = new Order();
        order.setUserId(userId);
        order.setItems(items);
        order.setCreateTime(new Date());
        order.setStatus(OrderStatus.CREATED);
        
        // 计算订单总价
        double totalPrice = calculateTotalPrice(items);
        order.setTotalPrice(totalPrice);
        
        // 保存订单
        return repository.save(order);
    }
    
    /**
     * 计算订单总价
     * @param items 订单项列表
     * @return 总价
     */
    private double calculateTotalPrice(List<OrderItem> items) {
        double total = 0;
        for (OrderItem item : items) {
            total += item.getPrice() * item.getQuantity();
        }
        return total * (1 + TAX_RATE);
    }
    
    /**
     * 获取用户订单列表
     * @param userId 用户ID
     * @return 订单列表
     */
    public List<Order> getUserOrders(long userId) {
        return repository.findByUserId(userId);
    }
    
    /**
     * 取消订单
     * @param orderId 订单ID
     * @return 是否成功
     */
    public boolean cancelOrder(long orderId) {
        Order order = repository.findById(orderId);
        if (order == null) {
            return false;
        }
        
        // 检查订单状态
        if (order.getStatus() != OrderStatus.CREATED) {
            return false;
        }
        
        // 更新订单状态
        order.setStatus(OrderStatus.CANCELLED);
        repository.update(order);
        return true;
    }
    
    /**
     * 订单项内部类
     */
    public static class OrderItem {
        private long productId;
        private int quantity;
        private double price;
        
        public OrderItem(long productId, int quantity, double price) {
            this.productId = productId;
            this.quantity = quantity;
            this.price = price;
        }
        
        public long getProductId() {
            return productId;
        }
        
        public int getQuantity() {
            return quantity;
        }
        
        public double getPrice() {
            return price;
        }
    }
    
    /**
     * 订单状态枚举
     */
    public enum OrderStatus {
        CREATED, PAID, SHIPPED, DELIVERED, CANCELLED
    }
}